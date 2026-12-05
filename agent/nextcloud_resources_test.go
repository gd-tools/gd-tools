package agent

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestNextcloudResourcesAreAdditiveAfterPartialFailure(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	nxt := &protocol.Nextcloud{
		FQDN:    "cloud.example.test",
		Apps:    []string{"notes", "groupfolders"},
		Folders: []string{"Reports", "New Folder"},
		Users: []protocol.NextcloudUser{
			{Login: "alice", InitialPassword: "synthetic-old-password", DisplayName: "Original Profile"},
			{Login: "bob", InitialPassword: "synthetic-new-password", DisplayName: "Bob", Email: "bob@example.test"},
		},
		Groups: []protocol.NextcloudGroup{
			{Name: "staff", Members: []string{"alice", "bob"}},
			{Name: "new-group"},
		},
		Grants: []protocol.NextcloudGrant{
			{Folder: "Reports", Group: "staff", Write: true, Delete: true},
			{Folder: "New Folder", Group: "new-group", Write: true},
		},
	}
	var bobCreated, groupCreated, appInstalled, folderCreated, grantAdded bool
	failMembership := true
	staffHasBob := false
	var writes []string
	lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, dir, _ string, args ...string) (string, error) {
		if dir != lyt.DataPath(nxt.FQDN) {
			t.Fatal("incorrect Nextcloud target")
		}
		command := nextcloudTestInput(t, input, args, "occ.php")
		if command[0] == "--password-input" {
			want := []string{"--password-input", "synthetic-new-password", "--no-interaction", "user:add", "--password-from-env", "--display-name=Bob", "--email=bob@example.test", "--", "bob"}
			if !slices.Equal(command, want) || bobCreated {
				t.Fatal("unexpected user creation or password replacement")
			}
			bobCreated = true
			writes = append(writes, "user:add")
			return "", nil
		}
		cmd := command[1:]
		switch cmd[0] {
		case "user:list":
			if bobCreated {
				return `{"alice":"GUI Profile","bob":"Bob","manual-user":"Manual User"}`, nil
			}
			return `{"alice":"GUI Profile","manual-user":"Manual User"}`, nil
		case "group:list":
			if staffHasBob {
				return `{"staff":["alice","bob","manual-user"],"new-group":[],"manual-group":[]}`, nil
			}
			return `{"staff":["alice","manual-user"],"manual-group":[]}`, nil
		case "group:adduser":
			if !bobCreated || !slices.Equal(cmd, []string{"group:adduser", "--", "staff", "bob"}) {
				t.Fatal("changed an existing membership or added an unknown account")
			}
			if failMembership {
				return "", errors.New("temporary failure")
			}
			staffHasBob = true
		case "group:add":
			if !slices.Equal(cmd, []string{"group:add", "--", "new-group"}) {
				t.Fatal("unexpected group creation")
			}
			groupCreated = true
		case "app:list":
			if appInstalled {
				return `{"enabled":{"groupfolders":"1","manual-app":"1"},"disabled":{"notes":"1 (installed 1)"}}`, nil
			}
			return `{"enabled":{"manual-app":"1"},"disabled":{"notes":"1 (installed 1)"}}`, nil
		case "app:install":
			if !slices.Equal(cmd, []string{"app:install", "--", "groupfolders"}) {
				t.Fatal("changed an existing app")
			}
			appInstalled = true
		case "groupfolders:list":
			existing := `{"id":1,"mountPoint":"Reports","groups":{"staff":{"permissions":1},"manual-group":{"permissions":31}}},{"id":3,"mountPoint":"Manual folder","groups":[]}`
			if grantAdded {
				existing += `,{"id":2,"mountPoint":"New Folder","groups":{"new-group":{"permissions":7}}}`
			} else if folderCreated {
				existing += `,{"id":2,"mountPoint":"New Folder","groups":[]}`
			}
			return "[" + existing + "]", nil
		case "groupfolders:create":
			if !appInstalled || !slices.Equal(cmd, []string{"groupfolders:create", "--", "New Folder"}) {
				t.Fatal("changed an existing folder or used an unavailable app")
			}
			folderCreated = true
		case "groupfolders:group":
			if !groupCreated || !folderCreated || !slices.Equal(cmd, []string{"groupfolders:group", "--", "2", "new-group", "write"}) {
				t.Fatal("changed an existing grant or granted access before its prerequisites")
			}
			grantAdded = true
		default:
			t.Fatalf("unexpected Nextcloud mutation: %q", cmd[0])
		}
		writes = append(writes, cmd[0])
		return "", nil
	}}
	run := func() error {
		var result protocol.Builder
		return nextcloudResources(t.Context(), lyt, nxt, &result)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "add user") {
		t.Fatalf("membership failure was not returned: %v", err)
	}
	failMembership = false
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"user:add", "group:adduser", "group:add", "app:install", "groupfolders:create", "groupfolders:group"}; !slices.Equal(writes, want) {
		t.Fatalf("unexpected additions: %v", writes)
	}
	writes = nil
	if err := run(); err != nil || len(writes) != 0 {
		t.Fatalf("repeat deployment made changes: %v, %v", writes, err)
	}

	// Remove the desired grant, then simulate revocation in Nextcloud.
	nxt.Grants = nxt.Grants[:1]
	grantAdded = false
	if err := run(); err != nil || len(writes) != 0 {
		t.Fatalf("removed grant was reapplied: %v, %v", writes, err)
	}
}

func TestNextcloudAppProvisioningPreservesDisabledInstalledApps(t *testing.T) {
	for _, tc := range []struct {
		name, apps, want string
	}{
		{"empty disabled list", `{"enabled":{"files":true},"disabled":[]}`, "app:install"},
		{"bundled but uninstalled", `{"enabled":{"files":true},"disabled":{"notes":"1.0"}}`, "app:enable"},
		{"installed and disabled", `{"enabled":{"files":true},"disabled":{"notes":"1.0 (installed 1.0)"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			var actions []string
			lyt.Returner = appComposeReturner{runWithInput: func(_ context.Context, input io.Reader, _, _ string, args ...string) (string, error) {
				cmd := nextcloudTestInput(t, input, args, "occ.php")[1:]
				if cmd[0] == "app:list" {
					return tc.apps, nil
				}
				actions = append(actions, cmd[0])
				return "", nil
			}}
			var result protocol.Builder
			nxt := &protocol.Nextcloud{FQDN: "cloud.example.test", Apps: []string{"notes"}}
			if err := nextcloudResources(t.Context(), lyt, nxt, &result); err != nil {
				t.Fatal(err)
			}
			if strings.Join(actions, ",") != tc.want {
				t.Fatalf("app operations = %v, want %q", actions, tc.want)
			}
		})
	}
}
