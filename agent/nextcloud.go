package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"sync"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type nextcloudAppList struct {
	Enabled  map[string]string `json:"enabled"`
	Disabled map[string]string `json:"disabled"`
}

func NextcloudHandler(lyt *layout.Layout, nxt *protocol.Nextcloud) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if nxt == nil {
		return nil, fmt.Errorf("missing Nextcloud in NextcloudHandler()")
	}
	if nxt.FQDN == "" {
		return nil, fmt.Errorf("missing FQDN in NextcloudHandler()")
	}

	nextcloudReconcileMu.Lock()
	if nextcloudReconciles[nxt.FQDN] {
		nextcloudReconcileMu.Unlock()
		return nil, fmt.Errorf("Nextcloud %s: another reconciliation is running", nxt.FQDN)
	}
	nextcloudReconciles[nxt.FQDN] = true
	nextcloudReconcileMu.Unlock()
	defer func() {
		nextcloudReconcileMu.Lock()
		delete(nextcloudReconciles, nxt.FQDN)
		nextcloudReconcileMu.Unlock()
	}()

	if nxt.Settings == nil {
		return nil, fmt.Errorf("missing desired settings for Nextcloud %s", nxt.FQDN)
	}
	cfg := *nxt.Settings

	if cfg.InstanceID == "" || cfg.Salt == "" || cfg.Secret == "" || cfg.Admin == "" || cfg.LDAPBase == "" || cfg.LDAPPassword == "" {
		return nil, fmt.Errorf("incomplete desired identity or LDAP configuration for Nextcloud %s", nxt.FQDN)
	}

	ctx, cancel := context.WithTimeout(context.Background(), protocol.NextcloudReconcileTimeout)
	defer cancel()
	status, err := reconcileNextcloud(ctx, lyt, nxt, cfg)
	if err != nil {
		return nil, fmt.Errorf("Nextcloud %s: %w", nxt.FQDN, err)
	}
	return status, nil
}

var (
	nextcloudReconcileMu sync.Mutex
	nextcloudReconciles  = make(map[string]bool)
)

func nextcloudExec(ctx context.Context, lyt *layout.Layout, fqdn string, input io.Reader, args ...string) (string, error) {
	cmd := append([]string{"compose", "exec", "-T", "-u", "www-data", "app"}, args...)
	return lyt.OutputCommandRawDirContext(ctx, lyt.DataPath(fqdn), input, "docker", cmd...)
}

func nextcloudOCC(ctx context.Context, lyt *layout.Layout, fqdn string, args ...string) (string, error) {
	input, err := json.Marshal(append([]string{"--no-interaction"}, args...))
	if err != nil {
		return "", fmt.Errorf("encode occ arguments: %w", err)
	}
	output, err := nextcloudExec(ctx, lyt, fqdn, bytes.NewReader(input), "php", "/etc/gd-tools/occ.php")
	if ctx.Err() != nil {
		return "", fmt.Errorf("occ %s: %w", args[0], ctx.Err())
	}
	if err != nil {
		// Native diagnostics can contain configuration credentials and command arguments.
		return "", fmt.Errorf("occ %s failed; check the Nextcloud logs", args[0])
	}
	return output, nil
}

func nextcloudApps(ctx context.Context, lyt *layout.Layout, fqdn string, apps []string) ([]string, error) {
	if len(apps) == 0 {
		return nil, nil
	}
	var result []string

	output, err := nextcloudOCC(ctx, lyt, fqdn, "app:list", "--output=json")
	if err != nil {
		return nil, fmt.Errorf("Nextcloud app:list: %w", err)
	}

	var installed nextcloudAppList
	if err := json.Unmarshal([]byte(output), &installed); err != nil {
		return nil, err
	}

	for _, app := range apps {
		if _, ok := installed.Enabled[app]; ok {
			status := fmt.Sprintf("[ok] Nextcloud App %q is already enabled", app)
			result = append(result, status)
			continue
		}

		action := "app:install"
		msg := "installed"
		if _, ok := installed.Disabled[app]; ok {
			action = "app:enable"
			msg = "enabled"
		}

		if _, err := nextcloudOCC(ctx, lyt, fqdn, action, app); err != nil {
			return nil, err
		}

		status := fmt.Sprintf("[do] Nextcloud App %q has been %s", app, msg)
		result = append(result, status)
	}

	return result, nil
}

func nextcloudFolders(ctx context.Context, lyt *layout.Layout, fqdn string, folders []string) ([]string, error) {
	if len(folders) == 0 {
		return nil, nil
	}
	var result []string

	output, err := nextcloudOCC(ctx, lyt, fqdn, "groupfolders:list", "--output=json")
	if err != nil {
		return nil, err
	}

	var existing []struct {
		ID         int    `json:"id"`
		MountPoint string `json:"mountPoint"`
	}
	if err := json.Unmarshal([]byte(output), &existing); err != nil {
		return nil, err
	}

	for _, folder := range folders {
		found := false
		for _, item := range existing {
			if item.MountPoint == folder {
				found = true
				break
			}
		}

		if found {
			result = append(result, fmt.Sprintf("[ok] Nextcloud Folder %q exists already", folder))
			continue
		}

		if _, err := nextcloudOCC(ctx, lyt, fqdn, "groupfolders:create", folder); err != nil {
			return nil, fmt.Errorf("Nextcloud groupfolders:create %q: %w", folder, err)
		}

		result = append(result, fmt.Sprintf("[do] Nextcloud Folder %q has been created", folder))
	}

	return result, nil
}

func nextcloudGrants(ctx context.Context, lyt *layout.Layout, fqdn string, grants []protocol.NextGrant) ([]string, error) {
	if len(grants) == 0 {
		return nil, nil
	}
	var result []string

	output, err := nextcloudOCC(ctx, lyt, fqdn, "groupfolders:list", "--output=json")
	if err != nil {
		return nil, err
	}

	var folders []struct {
		ID         int             `json:"id"`
		MountPoint string          `json:"mountPoint"`
		Groups     json.RawMessage `json:"groups"`
	}

	if err := json.Unmarshal([]byte(output), &folders); err != nil {
		return nil, err
	}

	for _, grant := range grants {
		var id int
		var groups json.RawMessage
		found := false

		for _, folder := range folders {
			if folder.MountPoint == grant.Folder {
				id = folder.ID
				groups = folder.Groups
				found = true
				break
			}
		}

		if !found {
			return nil, fmt.Errorf("Nextcloud Folder %q not found", grant.Folder)
		}

		var existingGroups map[string]json.RawMessage

		if len(groups) > 0 && groups[0] == '{' {
			if err := json.Unmarshal(groups, &existingGroups); err != nil {
				return nil, err
			}
		}

		if _, ok := existingGroups[grant.Group]; ok {
			status := fmt.Sprintf("[ok] Nextcloud Grant %q -> %q exists already", grant.Group, grant.Folder)
			result = append(result, status)
			continue
		}

		if _, err := nextcloudOCC(
			ctx, lyt, fqdn,
			"groupfolders:group",
			strconv.Itoa(id),
			grant.Group,
		); err != nil {
			return nil, fmt.Errorf(
				"Nextcloud groupfolders:group %q -> %q: %w",
				grant.Group, grant.Folder, err,
			)
		}

		status := fmt.Sprintf("[do] Nextcloud Grant %q -> %q has been created", grant.Group, grant.Folder)
		result = append(result, status)
	}

	return result, nil
}
