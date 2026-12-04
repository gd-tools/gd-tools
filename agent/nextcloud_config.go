package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type nextcloudStatus struct {
	Installed      *bool `json:"installed"`
	Maintenance    *bool `json:"maintenance"`
	NeedsDBUpgrade *bool `json:"needsDbUpgrade"`
}

func nextcloudInstallation(ctx context.Context, lyt *layout.Layout, fqdn string) (bool, error) {
	out, err := nextcloudOCC(ctx, lyt, fqdn, "status", "--output=json")
	if err != nil {
		return false, fmt.Errorf("determine installation state: %w", err)
	}
	var status nextcloudStatus
	if err := json.Unmarshal([]byte(out), &status); err != nil ||
		status.Installed == nil || status.Maintenance == nil || status.NeedsDBUpgrade == nil {
		return false, fmt.Errorf("occ status did not report a complete installation state")
	}
	if *status.Maintenance {
		return false, fmt.Errorf("maintenance mode is active")
	}
	if *status.NeedsDBUpgrade {
		if !*status.Installed {
			return false, fmt.Errorf("uninstalled Nextcloud unexpectedly reports a pending upgrade")
		}
		// The image may already have copied its PHP files when an upgrade
		// was interrupted. In that case the next entrypoint skips occ upgrade.
		// Nextcloud itself validates the upgrade path before changing the schema.
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "upgrade"); err != nil {
			return false, fmt.Errorf("database upgrade is pending and could not be completed: %w", err)
		}
		out, err = nextcloudOCC(ctx, lyt, fqdn, "status", "--output=json")
		var after nextcloudStatus
		if err != nil || json.Unmarshal([]byte(out), &after) != nil ||
			after.Installed == nil || !*after.Installed ||
			after.Maintenance == nil || *after.Maintenance ||
			after.NeedsDBUpgrade == nil || *after.NeedsDBUpgrade {
			return false, fmt.Errorf("Nextcloud did not report a ready installation after the database upgrade")
		}
	}
	return *status.Installed, nil
}

func reconcileNextcloud(ctx context.Context, lyt *layout.Layout, nxt *protocol.Nextcloud, cfg protocol.NextcloudSettings) ([]string, error) {
	fqdn := nxt.FQDN
	var result protocol.Builder
	installed, err := nextcloudInstallation(ctx, lyt, fqdn)
	if err != nil {
		return nil, err
	}
	if !installed {
		input, err := json.Marshal([]string{cfg.InstanceID, cfg.Salt, cfg.Secret})
		if err != nil {
			return nil, fmt.Errorf("encode installation identity: %w", err)
		}
		out, err := nextcloudExec(ctx, lyt, fqdn, bytes.NewReader(input), "php", "/etc/gd-tools/install.php")
		if ctx.Err() != nil {
			return nil, fmt.Errorf("installation: %w", ctx.Err())
		}
		if err != nil {
			for _, reason := range []string{
				"database is not empty", "database is not reachable with configured credentials",
				"unexpected existing configuration", "data directory is not empty",
				"existing instance identity differs", "existing database configuration differs",
				"existing database type differs", "could not read or prepare Nextcloud configuration",
			} {
				if strings.Contains(out, "initialization refused: "+reason+"\n") {
					return nil, fmt.Errorf("initialization refused: %s", reason)
				}
			}
			return nil, fmt.Errorf("native Nextcloud installation failed; check the Nextcloud logs")
		}
		installed, err = nextcloudInstallation(ctx, lyt, fqdn)
		if err != nil {
			return nil, err
		}
		if !installed {
			return nil, fmt.Errorf("installation completed without reporting an installed instance")
		}
		result.Add("[do] Nextcloud installation completed")
	}

	if err := nextcloudConfigure(ctx, lyt, fqdn, cfg); err != nil {
		return nil, err
	}
	if _, err := nextcloudApps(ctx, lyt, fqdn, []string{"user_ldap"}); err != nil {
		return nil, err
	}
	if err := nextcloudLDAP(ctx, lyt, fqdn, cfg); err != nil {
		return nil, err
	}

	lines, err := nextcloudApps(ctx, lyt, fqdn, nxt.Apps)
	if err != nil {
		return nil, err
	}
	result.Append(lines...)
	lines, err = nextcloudFolders(ctx, lyt, fqdn, nxt.Folders)
	if err != nil {
		return nil, err
	}
	result.Append(lines...)
	lines, err = nextcloudGrants(ctx, lyt, fqdn, nxt.Grants)
	if err != nil {
		return nil, err
	}
	result.Append(lines...)

	if _, err := nextcloudExec(ctx, lyt, fqdn, nil, "php", "/etc/gd-tools/ready.php", "127.0.0.1"); err != nil || ctx.Err() != nil {
		return nil, fmt.Errorf("local Nextcloud HTTP readiness check failed")
	}
	mode, err := nextcloudOCC(ctx, lyt, fqdn, "config:app:get", "core", "backgroundjobs_mode", "--default-value=ajax")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(mode) == "ajax" {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "background:cron"); err != nil {
			return nil, err
		}
	}

	result.Add("[ok] Nextcloud is ready locally")
	return result.Lines(), nil
}

type nextcloudSystemSetting struct {
	key   string
	value string
	kind  string
	child string
}

func nextcloudConfigure(ctx context.Context, lyt *layout.Layout, fqdn string, cfg protocol.NextcloudSettings) error {
	out, err := nextcloudOCC(ctx, lyt, fqdn, "config:list", "system", "--private", "--output=json")
	if err != nil {
		return err
	}
	var current struct {
		System map[string]json.RawMessage `json:"system"`
	}
	if err := json.Unmarshal([]byte(out), &current); err != nil || current.System == nil {
		return fmt.Errorf("occ config:list did not report system configuration")
	}
	for _, identity := range []struct{ key, want string }{
		{"instanceid", cfg.InstanceID}, {"passwordsalt", cfg.Salt}, {"secret", cfg.Secret},
	} {
		var have string
		if err := json.Unmarshal(current.System[identity.key], &have); err != nil || have != identity.want {
			return fmt.Errorf("existing %s does not match the configured Nextcloud identity; reconcile it explicitly", identity.key)
		}
	}

	out, err = nextcloudOCC(ctx, lyt, fqdn, "user:info", cfg.Admin, "--output=json")
	if err != nil {
		return fmt.Errorf("verify configured local administrator: %w", err)
	}
	var admin struct {
		ID      string   `json:"user_id"`
		Backend string   `json:"backend"`
		Groups  []string `json:"groups"`
		Name    string   `json:"display_name"`
		Email   string   `json:"email"`
		Enabled bool     `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(out), &admin); err != nil || admin.ID != cfg.Admin ||
		admin.Backend != "Database" || !admin.Enabled || !slices.Contains(admin.Groups, "admin") {
		return fmt.Errorf("configured administrator does not match an enabled local Nextcloud administrator")
	}

	// Caddy strips the public prefix. Apache always rewrites relative to its own root.
	const rewriteBase = "/"
	settings := []nextcloudSystemSetting{
		{key: "htaccess.RewriteBase", value: rewriteBase},
		{key: "overwriteprotocol", value: "https"}, {key: "overwrite.cli.url", value: cfg.URL},
		{key: "memcache.local", value: `\OC\Memcache\APCu`},
		{key: "memcache.locking", value: `\OC\Memcache\Redis`},
		{key: "redis", child: "host", value: "redis"}, {key: "redis", child: "port", value: "6379", kind: "integer"},
		{key: "default_phone_region", value: cfg.Region}, {key: "default_language", value: cfg.Language},
		{key: "mail_smtpmode", value: "smtp"}, {key: "mail_smtphost", value: cfg.MailHost},
		{key: "mail_smtpport", value: "465", kind: "integer"}, {key: "mail_smtpsecure", value: "ssl"},
		{key: "mail_smtpauth", value: "true", kind: "boolean"}, {key: "mail_smtpname", value: cfg.MailUser},
		{key: "mail_smtppassword", value: cfg.MailPassword}, {key: "mail_from_address", value: cfg.MailLocal},
		{key: "mail_domain", value: cfg.MailDomain}, {key: "versions_retention_obligation", value: "0"},
		{key: "maintenance_window_start", value: "1", kind: "integer"},
		{key: "simpleSignUpLink.shown", value: "false", kind: "boolean"},
		{key: "knowledgebaseenabled", value: "false", kind: "boolean"},
		{key: "profile.enabled", value: "false", kind: "boolean"},
		{key: "lost_password_link", value: "false", kind: "boolean"},
	}
	if cfg.SubDir != "" || current.System["overwritewebroot"] != nil {
		settings = append(settings, nextcloudSystemSetting{key: "overwritewebroot", value: cfg.SubDir})
	}
	for _, setting := range settings {
		have := current.System[setting.key]
		if setting.child != "" && have != nil {
			var children map[string]json.RawMessage
			if err := json.Unmarshal(have, &children); err != nil {
				return fmt.Errorf("unexpected structure of Nextcloud setting %s", setting.key)
			}
			have = children[setting.child]
		}
		// Compare decoded scalar strings so equivalent JSON escapes are equal.
		if setting.kind == "" {
			var value string
			if err := json.Unmarshal(have, &value); err == nil && value == setting.value {
				continue
			}
		} else if string(have) == setting.value {
			continue
		}
		args := []string{"config:system:set", setting.key}
		if setting.child != "" {
			args = append(args, setting.child)
		}
		if setting.kind != "" {
			args = append(args, "--type="+setting.kind)
		}
		if _, err := nextcloudOCC(ctx, lyt, fqdn, append(args, "--value="+setting.value)...); err != nil {
			return fmt.Errorf("configure %s: %w", setting.key, err)
		}
	}
	for _, pair := range []struct{ name, value string }{{"trusted_domains", fqdn}, {"trusted_proxies", cfg.TrustedProxy}} {
		if err := nextcloudEnsureTrusted(ctx, lyt, fqdn, pair.name, pair.value, current.System[pair.name]); err != nil {
			return err
		}
	}
	out, err = nextcloudExec(ctx, lyt, fqdn, nil, "cat", "/var/www/html/.htaccess")
	found := slices.ContainsFunc(strings.Split(out, "\n"), func(line string) bool {
		return strings.TrimSpace(line) == "RewriteBase "+rewriteBase
	})
	if err != nil || !found {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "maintenance:update:htaccess"); err != nil {
			return err
		}
	}

	if cfg.AdminName != "" && (admin.Name == "" || admin.Name == cfg.Admin) && admin.Name != cfg.AdminName {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "user:setting", cfg.Admin, "settings", "display_name", cfg.AdminName); err != nil {
			return err
		}
	}
	if cfg.AdminEmail != "" && admin.Email == "" {
		if _, err := nextcloudOCC(ctx, lyt, fqdn, "user:setting", cfg.Admin, "settings", "email", cfg.AdminEmail); err != nil {
			return err
		}
	}
	return nil
}

func nextcloudEnsureTrusted(ctx context.Context, lyt *layout.Layout, fqdn, key, value string, current json.RawMessage) error {
	var list []string
	var index int
	if current != nil && json.Unmarshal(current, &list) != nil {
		var entries map[string]string
		if err := json.Unmarshal(current, &entries); err != nil {
			return fmt.Errorf("unexpected %s structure", key)
		}
		for position, existing := range entries {
			if existing == value {
				return nil
			}
			number, err := strconv.Atoi(position)
			if err != nil || number < 0 {
				return fmt.Errorf("unexpected %s index", key)
			}
			index = max(index, number+1)
		}
	} else {
		if slices.Contains(list, value) {
			return nil
		}
		index = len(list)
	}
	_, err := nextcloudOCC(ctx, lyt, fqdn, "config:system:set", key, strconv.Itoa(index), "--value="+value)
	return err
}
