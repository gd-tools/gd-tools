package agent

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/go-ldap/ldap/v3"
)

func TestLDAPUserUpdatePassword(t *testing.T) {
	const storedHash = "{ARGON2}synthetic-old-hash"
	const newHash = "{ARGON2}synthetic-new-hash"
	for _, tt := range []struct {
		name    string
		current []string
		desired string
		replace bool
	}{
		{"changed", []string{storedHash}, newHash, true},
		{"unchanged", []string{newHash}, newHash, false},
		{"unavailable", nil, newHash, true},
		{"no desired hash", []string{storedHash}, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entry := ldap.NewEntry("uid=alice,ou=users,dc=example,dc=test", map[string][]string{
				"cn":           {"Alice Example"},
				"sn":           {"Example"},
				"givenName":    {"Alice"},
				"userPassword": tt.current,
			})
			usr := app.User{Login: "alice", FirstName: "Alice", LastName: "Example", PswdHash: tt.desired}
			req := ldapUserUpdate(entry.DN, entry, usr, usr.LastName)
			if !tt.replace {
				if len(req.Changes) != 0 {
					t.Fatal("unexpected LDAP update")
				}
				return
			}
			if len(req.Changes) != 1 {
				t.Fatalf("got %d LDAP changes, want 1", len(req.Changes))
			}
			change := req.Changes[0]
			if change.Operation != ldap.ReplaceAttribute || change.Modification.Type != "userPassword" ||
				!slices.Equal(change.Modification.Vals, []string{tt.desired}) {
				t.Fatal("expected a replacement of the LDAP password hash")
			}
		})
	}
}

func TestLDAPArgon2UsesLayoutStatePath(t *testing.T) {
	base := t.TempDir()
	lyt := layout.Test(base)
	runner := &fileRunner{fs: lyt.FS}
	lyt.Runner = runner
	if _, err := ldapArgon2(lyt, &app.LDAP{}); err != nil {
		t.Fatal(err)
	}
	want := []string{"-Y", "EXTERNAL", "-H", "ldapi:///", "-f",
		filepath.Join(base, "var", "lib", "gd-tools", "ldap", "argon2.ldif")}
	if runner.name != "ldapmodify" || !slices.Equal(runner.args, want) {
		t.Fatalf("command = %s %v, want ldapmodify %v", runner.name, runner.args, want)
	}
}
