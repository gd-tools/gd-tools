package agent

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/afero"
)

var seafileDeployMu sync.Mutex

func handleSeafile(lyt *layout.Layout, sea *protocol.Seafile) ([]string, error) {
	fqdn := sea.FQDN
	if err := resource.ValidateDomainName(&fqdn); err != nil || fqdn != sea.FQDN {
		return nil, fmt.Errorf("Seafile deployment requires a valid FQDN")
	}
	if sea.VerifyHTTPS {
		ctx, cancel := context.WithTimeout(context.Background(), protocol.SeafileHTTPSTimeout)
		defer cancel()
		if err := waitSeafileLogin(ctx, sea); err != nil {
			return nil, fmt.Errorf("Seafile %s: HTTPS through Caddy: %w", fqdn, err)
		}
		status := []string{fmt.Sprintf("[ok] %s: Seafile login and TLS certificate are ready through Caddy", fqdn)}
		if !sea.HasResources() {
			return status, nil
		}
		return provisionSeafileResources(sea, status)
	}
	if sea.Project == "" || sea.Port < 1 || sea.Port > 65535 {
		return nil, fmt.Errorf("Seafile deployment requires a project and local port")
	}
	if err := seafileEnvironment(lyt, sea); err != nil {
		return nil, fmt.Errorf("Seafile %s: prepare credentials: %w", fqdn, err)
	}

	dir := lyt.DataPath(fqdn)
	status, err := startAppCompose(lyt, dir, fqdn, sea.Project, sea.Pull)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if err := waitSeafileLogin(ctx, sea); err != nil {
		return nil, fmt.Errorf("Seafile %s: %w", fqdn, err)
	}

	// Check the native bootstrap result without logging in, changing accounts
	// or assuming that the original administrator still manages the instance.
	const checkAdmin = `MYSQL_PWD="$MARIADB_ROOT_PASSWORD" exec mariadb --user=root --batch --skip-column-names --execute="SELECT EXISTS (SELECT 1 FROM ccnet_db.EmailUser WHERE is_staff = 1 AND is_active = 1)"`
	out, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "exec", "-T", "db", "sh", "-ec", checkAdmin)
	if err != nil || strings.TrimSpace(out) != "1" {
		return nil, fmt.Errorf("Seafile %s: could not verify an active administrator in the initialized database", fqdn)
	}

	changed, err := disableSeafileSearch(ctx, lyt, fqdn)
	if err != nil {
		return nil, fmt.Errorf("Seafile %s: disable search: %w", fqdn, err)
	}
	if changed {
		if err := waitSeafileLogin(ctx, sea); err != nil {
			return nil, fmt.Errorf("Seafile %s: after applying search configuration: %w", fqdn, err)
		}
	}
	return append(status, fmt.Sprintf("[ok] %s: Seafile login and administrator are ready", fqdn)), nil
}

func seafileEnvironment(lyt *layout.Layout, sea *protocol.Seafile) error {
	path := lyt.DataPath(sea.FQDN, ".env")
	if _, err := lyt.FS.Stat(path); err == nil {
		return lyt.FS.Chmod(path, 0o600)
	} else if !os.IsNotExist(err) {
		return err
	}

	// Missing secrets on an initialized installation require recovery of the
	// original file. Generating new values would invalidate existing credentials.
	for _, name := range []string{"db", "shared"} {
		dataPath := lyt.DataPath(sea.FQDN, name)
		exists, err := afero.Exists(lyt.FS, dataPath)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		empty, err := afero.IsEmpty(lyt.FS, dataPath)
		if err != nil {
			return err
		}
		if !empty {
			return fmt.Errorf("missing .env for existing %s data", name)
		}
	}
	if sea.Admin == "" || sea.AdminPassword == "" || strings.ContainsRune(sea.Admin+sea.AdminPassword, 0) {
		return fmt.Errorf("invalid initial administrator credentials")
	}

	// Compose expands dollars and escape sequences in double-quoted dotenv values.
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", "$$", "\n", `\n`, "\r", `\r`)
	env := fmt.Sprintf("GDT_SEAFILE_DB_ROOT_PASSWORD=%s\nGDT_SEAFILE_DB_PASSWORD=%s\nGDT_SEAFILE_JWT_KEY=%s\n"+
		"GDT_SEAFILE_ADMIN=\"%s\"\nGDT_SEAFILE_ADMIN_PASSWORD=\"%s\"\n",
		protocol.CreatePassword(40), protocol.CreatePassword(40), protocol.CreatePassword(48),
		escape.Replace(sea.Admin), escape.Replace(sea.AdminPassword))
	_, err := resource.SaveFile(lyt.FS, path, []byte(env))
	return err
}

func disableSeafileSearch(ctx context.Context, lyt *layout.Layout, fqdn string) (bool, error) {
	dir := lyt.DataPath(fqdn)
	path := lyt.DataPath(fqdn, "shared", "seafile", "conf", "seafevents.conf")
	data, err := afero.ReadFile(lyt.FS, path)
	if err != nil {
		return false, err
	}
	updated := seafileSearchConfig(string(data))
	if updated == string(data) {
		return false, nil
	}
	info, err := lyt.FS.Stat(path)
	if err != nil {
		return false, err
	}

	// Stop before writing so that a later Compose up applies the change even
	// if the current request fails between the config write and the start.
	if _, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "stop", "seafile"); err != nil {
		return false, fmt.Errorf("could not stop the Seafile container")
	}
	_, writeErr := resource.SaveFileMode(lyt.FS, path, []byte(updated), info.Mode().Perm())
	_, startErr := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "start", "seafile")
	if startErr != nil {
		return false, fmt.Errorf("could not restart the Seafile container after the configuration update")
	}
	return writeErr == nil, writeErr
}

var seafileINISection = regexp.MustCompile(`^\[([^]]+)\]`)
var seafileINIEnabled = regexp.MustCompile(`(?i)^enabled\s*[:=]`)

func seafileSearchConfig(config string) string {
	eol := "\n"
	if strings.Contains(config, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.SplitAfter(config, "\n")
	var result strings.Builder
	section := ""
	hasEnabled, hasIndex := false, false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if match := seafileINISection.FindStringSubmatch(trimmed); match != nil {
			if (section == "INDEX FILES" || section == "SEASEARCH") && !hasEnabled {
				result.WriteString("enabled = false" + eol)
			}
			section, hasEnabled = match[1], false
			hasIndex = hasIndex || section == "INDEX FILES"
		}
		if section == "INDEX FILES" || section == "SEASEARCH" {
			if match := seafileINIEnabled.FindStringIndex(trimmed); match != nil {
				hasEnabled = true
				if !strings.EqualFold(strings.TrimSpace(trimmed[match[1]:]), "false") {
					line = "enabled = false" + eol
				}
			}
		}
		result.WriteString(line)
	}
	needsEnabled := (section == "INDEX FILES" || section == "SEASEARCH") && !hasEnabled
	if (needsEnabled || !hasIndex) && config != "" && !strings.HasSuffix(config, "\n") {
		result.WriteString(eol)
	}
	if needsEnabled {
		result.WriteString("enabled = false" + eol)
	}
	if !hasIndex {
		result.WriteString(eol + "[INDEX FILES]" + eol + "enabled = false" + eol)
	}
	return result.String()
}

func seafileHTTPClient(https bool, timeout time.Duration) *http.Client {
	transport := &http.Transport{}
	if https {
		// Check the public hostname and certificate through local Caddy. The
		// Caddy activation already checks public DNS against the hosting server.
		dialer := &net.Dialer{}
		transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, "127.0.0.1:443")
		}
	}
	return &http.Client{
		Transport: transport, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func waitSeafileLogin(ctx context.Context, sea *protocol.Seafile) error {
	client := seafileHTTPClient(sea.VerifyHTTPS, 5*time.Second)
	defer client.CloseIdleConnections()
	origin := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(sea.Port))
	if sea.VerifyHTTPS {
		origin = "https://" + sea.FQDN
	}
	url := origin + "/accounts/login/"
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Host = sea.FQDN
		req.Header.Set("X-Forwarded-Host", sea.FQDN)
		req.Header.Set("X-Forwarded-Proto", "https")
		resp, err := client.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			page := string(body)
			if readErr == nil && resp.StatusCode == http.StatusOK && strings.Contains(page, `name="csrfmiddlewaretoken"`) &&
				strings.Contains(page, `name="login"`) && strings.Contains(page, `name="password"`) {
				return nil
			}
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for the Seahub login form: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}
