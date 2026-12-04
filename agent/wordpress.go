package agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// WordPressHandler checks the database state and the matching local WordPress page.
func WordPressHandler(lyt *layout.Layout, wpr *protocol.WordPress) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if wpr == nil || wpr.FQDN == "" || wpr.PublicHost == "" || wpr.Port < 1 || wpr.Port > 65535 {
		return nil, fmt.Errorf("WordPress readiness requires the instance FQDN, public host and local port")
	}

	ctx, cancel := context.WithTimeout(context.Background(), protocol.WordPressReadinessTimeout)
	defer cancel()
	dir := lyt.DataPath(wpr.FQDN)
	state, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "exec", "-T",
		"-u", "www-data", "app", "php", "-d", "display_errors=0", "-d", "log_errors=0", "/etc/gd-tools/ready.php")
	if ctx.Err() != nil {
		return nil, fmt.Errorf("WordPress %s: database and bootstrap check: %w", wpr.FQDN, ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("WordPress %s: could not run the local PHP state probe", wpr.FQDN)
	}

	var path, page, ready string
	var markers []string
	switch strings.TrimSpace(state) {
	case "installed":
		path, page, ready = "/wp-login.php", "login", "installation is ready locally"
		markers = []string{`id="loginform"`, `name="log"`, `name="pwd"`, `action="https://` + wpr.PublicHost + `/wp-login.php"`}
	case "installer":
		path, page, ready = "/wp-admin/install.php?step=1", "browser installer", "browser installer is ready; complete setup in the browser"
		markers = []string{`id="setup"`, `action="install.php?step=2"`, `name="weblog_title"`, `name="admin_password"`}
	case "database-error":
		return nil, fmt.Errorf("WordPress %s: could not connect to or query its database with the configured settings", wpr.FQDN)
	case "configuration-error":
		return nil, fmt.Errorf("WordPress %s: missing or unsupported WordPress configuration", wpr.FQDN)
	case "bootstrap-error":
		return nil, fmt.Errorf("WordPress %s: PHP or WordPress bootstrap failed", wpr.FQDN)
	case "initializing":
		return nil, fmt.Errorf("WordPress %s: WordPress is in maintenance mode; retry when it is finished", wpr.FQDN)
	case "incomplete-database":
		return nil, fmt.Errorf("WordPress %s: existing database has an incomplete WordPress schema; inspect it before proceeding", wpr.FQDN)
	case "database-upgrade":
		return nil, fmt.Errorf("WordPress %s: database upgrade is required; run the native WordPress database upgrade and retry", wpr.FQDN)
	case "database-newer":
		return nil, fmt.Errorf("WordPress %s: database schema is newer than the running WordPress core", wpr.FQDN)
	default:
		// Native output may contain credentials, paths or query text.
		return nil, fmt.Errorf("WordPress %s: local PHP state probe returned an indeterminate state", wpr.FQDN)
	}

	if err := wordpressLocalPage(ctx, wpr, path, markers); err != nil {
		return nil, fmt.Errorf("WordPress %s: local %s readiness: %w", wpr.FQDN, page, err)
	}
	return []string{fmt.Sprintf("[ok] %s: WordPress %s", wpr.FQDN, ready)}, nil
}

func wordpressLocalPage(ctx context.Context, wpr *protocol.WordPress, path string, markers []string) error {
	// Match Caddy's public Host and HTTPS indication without following redirects.
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(wpr.Port))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+path, nil)
	if err != nil {
		return fmt.Errorf("could not create the local HTTP request")
	}
	req.Host = wpr.PublicHost
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", wpr.PublicHost)
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("no response from local Apache")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("could not read the local HTTP response")
	}
	for {
		_, after, found := bytes.Cut(body, []byte("<form "))
		if !found {
			break
		}
		form, rest, closed := bytes.Cut(after, []byte("</form>"))
		if !closed {
			break
		}
		matches := true
		for _, marker := range markers {
			if !bytes.Contains(form, []byte(marker)) {
				matches = false
				break
			}
		}
		if matches {
			return nil
		}
		body = rest
	}
	return fmt.Errorf("HTTP response did not contain the expected WordPress form")
}
