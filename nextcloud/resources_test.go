package nextcloud

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestNextcloudResourceCRUDPersistsLocalConfiguration(t *testing.T) {
	org, output := nextcloudTestOrganization(t)
	addTestNextcloud(t, org)
	run := func(verb, kind string, args ...string) {
		t.Helper()
		if err := executeNextcloudCommand(ResourceCommand(verb, kind), append([]string{testCloud}, args...)...); err != nil {
			t.Fatalf("%s %s: %v", verb, kind, err)
		}
	}
	run("create", "app", "notes")
	run("update", "app", "notes", "groupfolders")
	run("create", "folder", "Drafts")
	run("update", "folder", "Drafts", "Reports")
	run("create", "user", "alice", "--email", "alice@example.test")
	initial := readStoredNextclouds(t, org)[0].Users[0].InitialPassword
	run("update", "user", "alice", "--display-name", "Alice Example", "--new-initial-password")
	run("create", "group", "staff")
	run("update", "group", "staff", "--add-user", "alice")
	run("create", "grant", "Reports", "staff")
	run("update", "grant", "Reports", "staff", "--write")

	stored := readStoredNextclouds(t, org)[0]
	user := stored.Users[0]
	if initial == "" || user.InitialPassword == "" || user.InitialPassword == initial || user.Email != "alice@example.test" || user.DisplayName != "Alice Example" {
		t.Fatal("configured user update or initial password generation failed")
	}
	if !slices.Equal(stored.Apps, []string{"groupfolders"}) || !slices.Equal(stored.Folders, []string{"Reports"}) ||
		!slices.Equal(stored.Groups[0].Members, []string{"alice"}) || !stored.Grants[0].Write {
		t.Fatal("configured app, folder, group, or grant was not updated")
	}

	before, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	output.Reset()
	run("show", "app", "groupfolders")
	run("show", "folder", "Reports")
	run("show", "user", "alice")
	run("show", "group", "staff")
	run("show", "grant", "Reports", "staff")
	for _, value := range []string{"groupfolders", "Reports", "alice@example.test", "staff", "write=true"} {
		if !strings.Contains(output.String(), value) {
			t.Errorf("show output omits %q", value)
		}
	}
	if strings.Contains(output.String(), user.InitialPassword) {
		t.Fatal("show exposed the initial password")
	}
	requireNextcloudError(t, executeNextcloudCommand(ResourceCommand("delete", "group"), testCloud, "staff"), "remove the configured grants")
	requireNextcloudError(t, executeNextcloudCommand(ResourceCommand("delete", "user"), testCloud, "alice"), "remove the configured membership")
	after, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("show or rejected delete changed the workspace")
	}

	run("delete", "grant", "Reports", "staff")
	run("delete", "group", "staff")
	run("delete", "user", "alice")
	run("delete", "folder", "Reports")
	run("delete", "app", "groupfolders")
	stored = readStoredNextclouds(t, org)[0]
	if len(stored.Apps)+len(stored.Folders)+len(stored.Users)+len(stored.Groups)+len(stored.Grants) != 0 {
		t.Fatal("delete did not remove the configured resources")
	}
}
