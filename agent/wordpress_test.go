package agent

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestWordPressReadiness(t *testing.T) {
	const host = "example.test"
	const login = `<form id="loginform" action="https://example.test/wp-login.php"><input name="log"><input name="pwd"></form>`
	const installer = `<form id="setup" action="install.php?step=2"><input name="weblog_title"><input name="admin_password"></form>`
	const secret = "synthetic-secret"
	for _, tc := range []struct {
		name, state, path, body, want string
		status                        int
		phpError                      bool
	}{
		{name: "fresh installer", state: "installer", path: "/wp-admin/install.php?step=1", body: installer, want: "complete setup in the browser"},
		{name: "existing installation", state: "installed", path: "/wp-login.php", body: login, want: "installation is ready locally"},
		{name: "database error", state: "database-error", want: "could not connect to or query"},
		{name: "bad configuration", state: "configuration-error", want: "unsupported WordPress configuration"},
		{name: "bootstrap error", state: "bootstrap-error", want: "bootstrap failed"},
		{name: "initializing", state: "initializing", want: "maintenance mode"},
		{name: "partial install", state: "incomplete-database", want: "incomplete WordPress schema"},
		{name: "schema upgrade", state: "database-upgrade", want: "database upgrade is required"},
		{name: "database newer than core", state: "database-newer", want: "schema is newer"},
		{name: "unknown state", state: secret, want: "indeterminate state"},
		{name: "PHP process fails", state: secret, phpError: true, want: "could not run the local PHP state probe"},
		{name: "generic 200 page", state: "installer", path: "/wp-admin/install.php?step=1", body: secret, want: "expected WordPress form"},
		{name: "HTTP redirect", state: "installed", path: "/wp-login.php", status: http.StatusFound, want: "HTTP status 302"},
		{name: "HTTP bootstrap error", state: "installed", path: "/wp-login.php", status: http.StatusInternalServerError, body: secret, want: "HTTP status 500"},
		{name: "wrong login origin", state: "installed", path: "/wp-login.php", body: strings.Replace(login, "https://", "http://", 1), want: "expected WordPress form"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hits := make(chan string, 2)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Host != host || r.Header.Get("X-Forwarded-Proto") != "https" || r.Header.Get("X-Forwarded-Host") != host {
					t.Error("readiness did not use the public proxy request headers")
				}
				hits <- r.URL.RequestURI()
				if tc.status != 0 {
					w.Header().Set("Location", "/never-follow")
					w.WriteHeader(tc.status)
				}
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			wpr := &protocol.WordPress{FQDN: "www.example.test", PublicHost: host, Port: server.Listener.Addr().(*net.TCPAddr).Port}
			lyt := layout.Test(t.TempDir())
			lyt.Returner = appComposeReturner{run: func(ctx context.Context, dir, name string, args ...string) (string, error) {
				if _, ok := ctx.Deadline(); !ok {
					t.Error("PHP probe has no deadline")
				}
				if got := strings.Join(args, " "); name != "docker" || dir != lyt.DataPath(wpr.FQDN) ||
					got != "compose exec -T -u www-data app php -d display_errors=0 -d log_errors=0 /etc/gd-tools/ready.php" {
					t.Error("unexpected PHP readiness command")
				}
				if tc.phpError {
					return tc.state, errors.New(secret)
				}
				return tc.state + "\n", nil
			}}
			lines, err := WordPressHandler(lyt, wpr)
			message := strings.Join(lines, "\n")
			wantSuccess := tc.body == installer || tc.body == login
			if (err == nil) != wantSuccess {
				t.Fatalf("readiness success = %t, want %t (%v)", err == nil, wantSuccess, err)
			}
			if err != nil {
				message = err.Error()
			}
			if strings.Contains(message, secret) || !strings.Contains(message, tc.want) {
				t.Errorf("unexpected readiness message: %s", message)
			}
			select {
			case path := <-hits:
				if path != tc.path || len(hits) != 0 {
					t.Errorf("HTTP probe targeted %q or followed a redirect", path)
				}
			default:
				if tc.path != "" {
					t.Errorf("expected a local HTTP request to %s", tc.path)
				}
			}
		})
	}
}

func TestWordPressLocalReadinessHonorsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	wpr := &protocol.WordPress{FQDN: "example.test", PublicHost: "example.test", Port: 8040}
	if err := wordpressLocalPage(ctx, wpr, "/wp-login.php", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("local HTTP readiness returned %v, want deadline exceeded", err)
	}
}
