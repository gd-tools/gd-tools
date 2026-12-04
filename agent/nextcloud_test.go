package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func nextcloudTestInput(t *testing.T, input io.Reader, args []string, script string) []string {
	t.Helper()
	if len(args) != 8 || args[7] != "/etc/gd-tools/"+script || input == nil {
		t.Fatalf("unexpected command or secret in process arguments: %v", args)
	}
	var values []string
	if err := json.NewDecoder(input).Decode(&values); err != nil {
		t.Fatalf("invalid private input: %v", err)
	}
	return values
}

func TestNextcloudDoesNotInstallOnUncertainOrProtectedState(t *testing.T) {
	for _, tc := range []struct {
		name, output, want string
		fail               bool
	}{
		{"failed status", "sensitive output", "determine installation state", true},
		{"missing status fields", `{"installed":false}`, "complete installation state", false},
		{"maintenance", `{"installed":true,"maintenance":true,"needsDbUpgrade":false}`, "maintenance mode", false},
		{"upgrade pending on uninstalled instance", `{"installed":false,"maintenance":false,"needsDbUpgrade":true}`, "unexpectedly reports a pending upgrade", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, _, _ string, args ...string) (string, error) {
				if call := nextcloudTestInput(t, input, args, "occ.php"); !slices.Equal(call, []string{"--no-interaction", "status", "--output=json"}) {
					t.Fatalf("unexpected command after uncertain state: %v", args)
				}
				if tc.fail {
					return tc.output, errors.New("sensitive output")
				}
				return tc.output, nil
			}}
			_, err := reconcileNextcloud(t.Context(), lyt, &protocol.Nextcloud{FQDN: "cloud.example.test"}, protocol.NextcloudSettings{})
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "sensitive") {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestNextcloudReconcilesAndResumesWithoutDuplicateResources(t *testing.T) {
	t.Run("root", func(t *testing.T) { testNextcloudReconcile(t, "") })
	t.Run("subdirectory", func(t *testing.T) { testNextcloudReconcile(t, "/service") })
}

func testNextcloudReconcile(t *testing.T, subDir string) {
	t.Helper()
	lyt := layout.Test(t.TempDir())
	nxt := &protocol.Nextcloud{
		FQDN: "cloud.example.test", Apps: []string{"groupfolders"}, Folders: []string{"Shared"},
		Grants: []protocol.NextGrant{{Folder: "Shared", Group: "staff"}},
	}
	cfg := protocol.NextcloudSettings{
		InstanceID: "ocidentity", Salt: "salt", Secret: "secret", Admin: "admin",
		LDAPBase: "dc=example,dc=test", LDAPPassword: "bind-password", URL: "https://cloud.example.test" + subDir, SubDir: subDir,
		TrustedProxy: "172.22.0.1",
	}
	system := map[string]json.RawMessage{
		"instanceid": json.RawMessage(`"ocidentity"`), "passwordsalt": json.RawMessage(`"salt"`), "secret": json.RawMessage(`"secret"`),
		"trusted_domains": json.RawMessage(`["manually-added.example.test"]`),
	}
	ldap := nextcloudLDAPConfigs{
		"s13": {"ldapBase": json.RawMessage(`["dc=example,dc=test"]`), "ldapHost": json.RawMessage(`"host.docker.internal"`)},
		"s08": {"ldapBase": json.RawMessage(`["dc=elsewhere"]`), "ldapConfigurationActive": json.RawMessage(`"1"`)},
	}
	enabled := map[string]string{"user_ldap": "1"}
	installed, folder, granted := false, false, false
	failLDAP, failReady := true, false
	var installs, writes, reads, rewrites int
	var htaccess string
	mode := "ajax"
	marshal := func(value any) string {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, _, _ string, args ...string) (string, error) {
		if args[6] == "cat" && args[7] == "/var/www/html/.htaccess" {
			return htaccess, nil
		}
		switch args[7] {
		case "/etc/gd-tools/install.php":
			if got := nextcloudTestInput(t, input, args, "install.php"); !slices.Equal(got, []string{cfg.InstanceID, cfg.Salt, cfg.Secret}) {
				t.Fatal("installation identity was not passed through stdin")
			}
			installs++
			installed = true
			return "", nil
		case "/etc/gd-tools/ready.php":
			reads++
			if failReady {
				return "", errors.New("not ready")
			}
			return "", nil
		}
		cmd := nextcloudTestInput(t, input, args, "occ.php")[1:]
		switch cmd[0] {
		case "status":
			return marshal(map[string]bool{"installed": installed, "maintenance": false, "needsDbUpgrade": false}), nil
		case "config:list":
			return marshal(map[string]map[string]json.RawMessage{"system": system}), nil
		case "user:info":
			return `{"user_id":"admin","backend":"Database","enabled":true,"groups":["admin"]}`, nil
		case "config:system:set":
			writes++
			key := cmd[1]
			if key == "secret" || key == "instanceid" || key == "passwordsalt" {
				t.Fatalf("attempted to write live identity %s", key)
			}
			value := strings.TrimPrefix(cmd[len(cmd)-1], "--value=")
			raw := json.RawMessage(marshal(value))
			if len(cmd) > 3 && strings.HasPrefix(cmd[len(cmd)-2], "--type=") {
				raw = json.RawMessage(value)
			}
			switch key {
			case "trusted_domains":
				if cmd[2] != "1" {
					t.Fatalf("existing trusted domain would be overwritten: %v", cmd)
				}
				system[key] = json.RawMessage(marshal([]string{"manually-added.example.test", value}))
			case "trusted_proxies":
				system[key] = json.RawMessage(marshal([]string{value}))
			case "redis":
				var sub map[string]json.RawMessage
				if system[key] == nil {
					sub = map[string]json.RawMessage{}
				} else if err := json.Unmarshal(system[key], &sub); err != nil {
					t.Fatal(err)
				}
				sub[cmd[2]] = raw
				system[key] = json.RawMessage(marshal(sub))
			default:
				system[key] = raw
			}
			return "", nil
		case "maintenance:update:htaccess":
			writes++
			rewrites++
			if system["htaccess.RewriteBase"] == nil {
				t.Fatal("regenerated .htaccess before setting RewriteBase")
			}
			var base string
			if err := json.Unmarshal(system["htaccess.RewriteBase"], &base); err != nil {
				t.Fatal(err)
			}
			htaccess = "  RewriteBase " + base + "\n"
			return "", nil
		case "app:list":
			return marshal(nextcloudAppList{Enabled: enabled}), nil
		case "app:install":
			writes++
			enabled[cmd[1]] = "1"
			return "", nil
		case "ldap:show-config":
			return marshal(ldap), nil
		case "ldap:set-config":
			writes++
			if cmd[1] != "s13" {
				t.Fatalf("incorrect LDAP configuration selected: %q", cmd[1])
			}
			ldap[cmd[1]][cmd[2]] = json.RawMessage(marshal(cmd[3]))
			return "", nil
		case "ldap:test-config":
			if failLDAP {
				return "bind-password", errors.New("bind-password")
			}
			return "", nil
		case "config:app:get":
			return mode, nil
		case "background:cron":
			writes++
			mode = "cron"
			return "", nil
		case "groupfolders:list":
			if !folder {
				return "[]", nil
			}
			if granted {
				return `[{"id":1,"mountPoint":"Shared","groups":{"staff":31}}]`, nil
			}
			return `[{"id":1,"mountPoint":"Shared","groups":{}}]`, nil
		case "groupfolders:create":
			writes++
			folder = true
			return "", nil
		case "groupfolders:group":
			writes++
			granted = true
			return "", nil
		default:
			t.Fatalf("unexpected occ command: %s", cmd[0])
			return "", nil
		}
	}}
	run := func() error {
		_, err := reconcileNextcloud(t.Context(), lyt, nxt, cfg)
		return err
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "did not pass") || strings.Contains(err.Error(), "bind-password") || granted || reads != 0 {
		t.Fatalf("LDAP failure did not prevent readiness and grants: %v", err)
	}
	failLDAP, failReady = false, true
	if err := run(); err == nil || !strings.Contains(err.Error(), "HTTP readiness") || !granted || installs != 1 {
		t.Fatalf("partial installation was not reconciled: %v", err)
	}
	failReady = false
	if err := run(); err != nil || mode != "cron" {
		t.Fatalf("Cron was not enabled after readiness: %v", err)
	}
	// Simulate an existing deployment with a stale Apache base. Outside a
	// subdirectory, also check that a stale public webroot is cleared.
	system["htaccess.RewriteBase"] = json.RawMessage(`"/service"`)
	htaccess = "  RewriteBase /service\n"
	if subDir == "" {
		system["overwritewebroot"] = json.RawMessage(`"/service"`)
	}
	if err := run(); err != nil || installs != 1 || rewrites != 2 || htaccess != "  RewriteBase /\n" {
		t.Fatalf("existing instance rewrite repair: %v, installs %d, rewrites %d, .htaccess %q", err, installs, rewrites, htaccess)
	}
	for key, want := range map[string]string{
		"htaccess.RewriteBase": "/", "overwritewebroot": subDir, "overwrite.cli.url": cfg.URL,
	} {
		if got := string(system[key]); got != marshal(want) {
			t.Errorf("%s = %s, want %q", key, got, want)
		}
	}
	// A deployment interrupted after saving config.php must still fix .htaccess.
	htaccess = "  RewriteBase /service\n"
	if err := run(); err != nil || rewrites != 3 || htaccess != "  RewriteBase /\n" {
		t.Fatalf("interrupted rewrite repair: %v, rewrites %d, .htaccess %q", err, rewrites, htaccess)
	}
	before := writes
	if err := run(); err != nil || writes != before || installs != 1 {
		t.Fatalf("idempotent repeat wrote configuration: %v, writes %d -> %d, installs %d", err, before, writes, installs)
	}
	cfg.Secret = "different"
	if err := run(); err == nil || !strings.Contains(err.Error(), "existing secret") || writes != before {
		t.Fatalf("conflicting identity was not protected: %v", err)
	}
}

func TestNextcloudRefusesInitializationWithExistingTables(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, _, _ string, args ...string) (string, error) {
		if args[7] == "/etc/gd-tools/install.php" {
			nextcloudTestInput(t, input, args, "install.php")
			return "initialization refused: database is not empty\n", errors.New("exit status 1")
		}
		if call := nextcloudTestInput(t, input, args, "occ.php"); len(call) > 1 && call[1] == "status" {
			return `{"installed":false,"maintenance":false,"needsDbUpgrade":false}`, nil
		}
		t.Fatalf("unexpected command: %v", args)
		return "", nil
	}}
	if _, err := reconcileNextcloud(t.Context(), lyt, &protocol.Nextcloud{FQDN: "cloud.example.test"}, protocol.NextcloudSettings{}); err == nil || !strings.Contains(err.Error(), "database is not empty") {
		t.Fatalf("expected refusal, got %v", err)
	}
}

func TestNextcloudResumesOnlySupportedPendingUpgrade(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		fails, remainsPending bool
		want                  string
	}{
		{name: "successful upgrade"},
		{name: "unsupported upgrade", fails: true, want: "could not be completed"},
		{name: "still pending", remainsPending: true, want: "did not report a ready installation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			var calls []string
			lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, _, _ string, args ...string) (string, error) {
				call := nextcloudTestInput(t, input, args, "occ.php")[1]
				calls = append(calls, call)
				if call == "upgrade" {
					if tc.fails {
						return "private diagnostic", errors.New("private diagnostic")
					}
					return "", nil
				}
				if len(calls) == 1 || tc.remainsPending {
					return `{"installed":true,"maintenance":false,"needsDbUpgrade":true}`, nil
				}
				return `{"installed":true,"maintenance":false,"needsDbUpgrade":false}`, nil
			}}
			installed, err := nextcloudInstallation(t.Context(), lyt, "cloud.example.test")
			if tc.want == "" {
				if err != nil || !installed {
					t.Fatalf("valid upgrade: installed = %t, %v", installed, err)
				}
			} else if err == nil || installed || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private") {
				t.Fatalf("upgrade outcome = %t, %v", installed, err)
			}
			want := []string{"status", "upgrade"}
			if !tc.fails {
				want = append(want, "status")
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("commands = %v, want %v", calls, want)
			}
		})
	}
}
