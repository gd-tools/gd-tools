package nextcloud

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/cobra"
)

func TestNextcloudResourceCRUDPersistsLocalConfiguration(t *testing.T) {
	org, output := nextcloudTestOrganization(t)
	addTestNextcloud(t, org)
	run := func(cmd *cobra.Command, args ...string) {
		t.Helper()
		if err := executeNextcloudCommand(cmd, append([]string{testCloud}, args...)...); err != nil {
			t.Fatalf("%s: %v", cmd.Name(), err)
		}
	}
	run(CreateAppCommand(), "notes")
	run(UpdateAppCommand(), "notes", "groupfolders")
	run(CreateFolderCommand(), "Drafts")
	run(UpdateFolderCommand(), "Drafts", "Reports")
	run(CreateUserCommand(), "alice", "--email", "alice@example.test")
	initial := readStoredNextclouds(t, org)[0].Users[0].InitialPassword
	if strings.Count(initial, "-") != 2 {
		t.Fatal("expected a three-word initial passphrase")
	}
	run(UpdateUserCommand(), "alice", "--display-name", "Alice Example")
	if readStoredNextclouds(t, org)[0].Users[0].InitialPassword != initial {
		t.Fatal("update without --password changed the initial password")
	}
	const replacement = " synthetic replacement! "
	run(UpdateUserCommand(), "alice", "--password", replacement)
	if readStoredNextclouds(t, org)[0].Users[0].InitialPassword != replacement {
		t.Fatal("update did not store the supplied initial password")
	}
	run(UpdateUserCommand(), "alice", "--password=")

	const explicit = " synthetic initial! "
	run(CreateUserCommand(), "bob", "--password", explicit)
	if readStoredNextclouds(t, org)[0].Users[1].InitialPassword != explicit {
		t.Fatal("create did not store the supplied initial password")
	}
	run(DeleteUserCommand(), "bob")
	requireNextcloudError(t, executeNextcloudCommand(CreateUserCommand(), testCloud, "bob", "--password="), "password must not be empty")
	if strings.Contains(output.String(), explicit) || strings.Contains(output.String(), replacement) {
		t.Fatal("create or update exposed an initial password")
	}
	run(CreateGroupCommand(), "staff")
	run(UpdateGroupCommand(), "staff", "--add-user", "alice")
	run(CreateGrantCommand(), "Reports", "staff")
	run(UpdateGrantCommand(), "Reports", "staff", "--write")

	stored := readStoredNextclouds(t, org)[0]
	user := stored.Users[0]
	if strings.Count(user.InitialPassword, "-") != 2 || user.InitialPassword == initial || user.Email != "alice@example.test" || user.DisplayName != "Alice Example" {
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
	run(ShowAppCommand(), "groupfolders")
	run(ShowFolderCommand(), "Reports")
	run(ShowUserCommand(), "alice")
	run(ShowGroupCommand(), "staff")
	run(ShowGrantCommand(), "Reports", "staff")
	for _, value := range []string{"groupfolders", "Reports", "alice@example.test", "staff", "write=true"} {
		if !strings.Contains(output.String(), value) {
			t.Errorf("show output omits %q", value)
		}
	}
	if strings.Contains(output.String(), user.InitialPassword) {
		t.Fatal("show exposed the initial password")
	}
	requireNextcloudError(t, executeNextcloudCommand(DeleteGroupCommand(), testCloud, "staff"), "remove the configured grants")
	requireNextcloudError(t, executeNextcloudCommand(DeleteUserCommand(), testCloud, "alice"), "remove the configured membership")
	after, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("show or rejected delete changed the workspace")
	}

	run(DeleteGrantCommand(), "Reports", "staff")
	run(DeleteGroupCommand(), "staff")
	run(DeleteUserCommand(), "alice")
	run(DeleteFolderCommand(), "Reports")
	run(DeleteAppCommand(), "groupfolders")
	stored = readStoredNextclouds(t, org)[0]
	if len(stored.Apps)+len(stored.Folders)+len(stored.Users)+len(stored.Groups)+len(stored.Grants) != 0 {
		t.Fatal("delete did not remove the configured resources")
	}
}
