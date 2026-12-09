package agent

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

func TestSeafileDeploy(t *testing.T) {
	const fqdn = "files.example.test"
	const login = `<form><input name="csrfmiddlewaretoken"><input name="login"><input name="password"></form>`
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/accounts/login/" || r.Host != fqdn || r.Header.Get("X-Forwarded-Proto") != "https" {
			t.Error("unexpected local readiness request")
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, login)
	}))
	defer web.Close()

	lyt := layout.Test(t.TempDir())
	sea := protocol.Seafile{
		FQDN: fqdn, Project: "files", Port: web.Listener.Addr().(*net.TCPAddr).Port,
		Admin: "admin@example.test", AdminPassword: `synthetic-$HOME-"`,
	}
	dir := lyt.DataPath(fqdn)
	events := lyt.DataPath(fqdn, "shared", "seafile", "conf", "seafevents.conf")
	var calls []string
	var noAdmin, failStart bool
	lyt.Returner = appComposeReturner{run: func(_ context.Context, workdir, name string, args ...string) (string, error) {
		if workdir != dir || name != "docker" {
			t.Fatalf("unexpected command in %q: %v", workdir, args)
		}
		call := strings.Join(args, " ")
		switch {
		case call == "compose config --images":
			calls = append(calls, "images")
			return "seafileltd/seafile-pro-mc:13.0-latest\nmariadb:10.11\nredis:7.4", nil
		case strings.HasPrefix(call, "compose up --pull "):
			calls = append(calls, args[3])
			if exists, _ := afero.Exists(lyt.FS, events); !exists {
				if err := lyt.FS.MkdirAll(lyt.DataPath(fqdn, "shared", "seafile", "conf"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := afero.WriteFile(lyt.FS, events, []byte("[INDEX FILES]\nenabled = true\ninterval = 10m\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		case strings.HasPrefix(call, "compose exec -T db "):
			calls = append(calls, "admin")
			if noAdmin {
				return "synthetic-secret", errors.New("synthetic-secret")
			}
			return "1\n", nil
		case call == "compose stop seafile":
			calls = append(calls, "stop")
		case call == "compose start seafile":
			calls = append(calls, "start")
			if failStart {
				return "synthetic-secret", errors.New("synthetic-secret")
			}
		default:
			t.Fatalf("unexpected command: %s", call)
		}
		return "", nil
	}}

	failStart = true
	if err := Dispatch(lyt, &protocol.Request{Seafile: &sea}, &protocol.Response{}); err == nil ||
		!strings.Contains(err.Error(), "could not restart") || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatalf("unexpected restart error: %v", err)
	}
	firstCalls := []string{"images", "missing", "admin", "stop", "start"}
	if !slices.Equal(calls, firstCalls) {
		t.Fatalf("first deployment commands = %v, want %v", calls, firstCalls)
	}
	content, err := afero.ReadFile(lyt.FS, events)
	if err != nil || string(content) != "[INDEX FILES]\nenabled = false\ninterval = 10m\n" {
		t.Fatalf("search configuration = %q, error %v", content, err)
	}
	envPath := lyt.DataPath(fqdn, ".env")
	firstEnv, err := afero.ReadFile(lyt.FS, envPath)
	if err != nil || !strings.Contains(string(firstEnv), `GDT_SEAFILE_ADMIN_PASSWORD="synthetic-$$HOME-\""`) {
		t.Fatal("initial administrator secret was not persisted literally")
	}
	values := make(map[string]string)
	for line := range strings.SplitSeq(string(firstEnv), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			values[key] = value
		}
	}
	if values["GDT_SEAFILE_ADMIN"] != `"admin@example.test"` {
		t.Error("credentials file is missing the initial administrator email")
	}
	for _, key := range []string{"GDT_SEAFILE_DB_ROOT_PASSWORD", "GDT_SEAFILE_DB_PASSWORD", "GDT_SEAFILE_JWT_KEY"} {
		if values[key] == "" {
			t.Errorf("credentials file is missing a value for %s", key)
		}
	}
	if info, err := lyt.FS.Stat(envPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("credentials file must have mode 0600")
	}

	calls = nil
	failStart = false
	sea.Pull, sea.AdminPassword = true, "different-synthetic-password"
	if err := Dispatch(lyt, &protocol.Request{Seafile: &sea}, &protocol.Response{}); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if !slices.Equal(calls, []string{"images", "always", "admin"}) {
		t.Fatalf("retry commands = %v", calls)
	}
	env, err := afero.ReadFile(lyt.FS, envPath)
	if err != nil || string(env) != string(firstEnv) {
		t.Fatal("retry changed the persisted credentials")
	}

	noAdmin = true
	if err := Dispatch(lyt, &protocol.Request{Seafile: &sea}, &protocol.Response{}); err == nil ||
		!strings.Contains(err.Error(), "active administrator") || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatalf("unexpected administrator error: %v", err)
	}
	if err := lyt.FS.Remove(envPath); err != nil {
		t.Fatal(err)
	}
	if err := Dispatch(lyt, &protocol.Request{Seafile: &sea}, &protocol.Response{}); err == nil ||
		!strings.Contains(err.Error(), "missing .env for existing shared data") {
		t.Fatalf("unexpected missing credentials error: %v", err)
	}
}

func TestSeafileSearchConfig(t *testing.T) {
	const before = "[OTHER]\nenabled=true\n[INDEX FILES]\ninterval=10m\n[SEASEARCH]\nenabled: true\n[UNRELATED]\nkey=value"
	const want = "[OTHER]\nenabled=true\n[INDEX FILES]\ninterval=10m\nenabled = false\n[SEASEARCH]\nenabled = false\n[UNRELATED]\nkey=value"
	if got := seafileSearchConfig(before); got != want || seafileSearchConfig(got) != got {
		t.Fatalf("unexpected search settings: %q", got)
	}
	const disabled = "[INDEX FILES]\r\nEnabled: False"
	if got := seafileSearchConfig(disabled); got != disabled {
		t.Fatalf("rewrote already disabled settings: %q", got)
	}
	const noSections = "# application settings"
	if got := seafileSearchConfig(noSections); got != noSections+"\n\n[INDEX FILES]\nenabled = false\n" {
		t.Fatalf("did not add explicit search setting: %q", got)
	}
}

func TestSeafileLoginRejectsRedirectAndGenericPage(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusFound} {
		web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", "https://files.example.test/accounts/login/")
			w.WriteHeader(status)
			fmt.Fprint(w, "synthetic-secret")
		}))
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
		err := waitSeafileLogin(ctx, &protocol.Seafile{
			FQDN: "files.example.test", Port: web.Listener.Addr().(*net.TCPAddr).Port,
		})
		cancel()
		web.Close()
		if !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "synthetic-secret") {
			t.Fatalf("unexpected readiness result for status %d: %v", status, err)
		}
	}
}
