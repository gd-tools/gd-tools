package user

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testUserOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})

	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),
	}
	resource.SetCurrentOrganization(org)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func runUserCommand(cmd *cobra.Command, args ...string) error {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func readStoredUsers(t *testing.T, org *resource.Organization) []app.User {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.AppUsers
}

func requireUserError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestCreateUserPersistsCentralUser(t *testing.T) {
	org, output := testUserOrganization(t)
	org.AppUsers = []app.User{{Login: "zoe"}}
	const password = "synthetic-passphrase"

	err := runUserCommand(CreateUserCommand(org.Layout), " alice ", "--first", "Alice", "--last", "Example",
		"--email", "alice@example.test", "--password", password)
	if err != nil {
		t.Fatal(err)
	}
	stored := readStoredUsers(t, org)
	if len(stored) != 2 || stored[0].Login != "alice" || stored[1].Login != "zoe" {
		t.Fatal("expected organization users sorted by login")
	}
	usr := stored[0]
	if usr.FullName() != "Alice Example" || usr.Email != "alice@example.test" ||
		usr.CreatedAt == 0 || usr.UpdatedAt != usr.CreatedAt {
		t.Fatal("stored user profile or timestamps are incorrect")
	}
	if usr.Password != password {
		t.Fatal("explicit password was not persisted")
	}
	if ok, err := app.Argon2idVerify(password, usr.PswdHash); err != nil || !ok {
		t.Fatal("stored hash does not match the password")
	}
	if strings.Contains(output.String(), password) {
		t.Fatal("output exposes the password")
	}
}

func TestCreateUserRejectsDuplicateLogin(t *testing.T) {
	org, _ := testUserOrganization(t)
	org.AppUsers = []app.User{{Login: "alice"}}
	requireUserError(t, runUserCommand(CreateUserCommand(org.Layout), "alice"), "exists already")
	if len(org.AppUsers) != 1 {
		t.Fatal("duplicate login changed the organization")
	}
}

func TestCreateUserRejectsBlankLogin(t *testing.T) {
	org, _ := testUserOrganization(t)
	for _, login := range []string{"", " \t "} {
		requireUserError(t, runUserCommand(CreateUserCommand(org.Layout), login), "no user login provided")
	}
	if len(org.AppUsers) != 0 {
		t.Fatal("blank login created a user")
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	org, _ := testUserOrganization(t)
	existing := app.User{Login: "alice", Email: "team@external.example"}
	org.AppUsers = []app.User{existing}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	for _, email := range []string{existing.Email, " TEAM@External.Example "} {
		requireUserError(t, runUserCommand(CreateUserCommand(org.Layout), "bob", "--last", "Example", "--email", email), "exists already")
		if users := org.AppUsers; len(users) != 1 || users[0] != existing {
			t.Fatal("duplicate email changed the live user list")
		}
		if users := readStoredUsers(t, org); len(users) != 1 || users[0] != existing {
			t.Fatal("duplicate email changed the stored user list")
		}
	}
}

func TestCreateUserAcceptsExternalEmailEqualToAnotherLogin(t *testing.T) {
	org, _ := testUserOrganization(t)
	const email = "bob@external.example"
	org.AppUsers = []app.User{{Login: email, Email: "alice@external.example"}}
	if err := runUserCommand(CreateUserCommand(org.Layout), "bob", "--last", "Example", "--email", email); err != nil {
		t.Fatal(err)
	}
	stored := readStoredUsers(t, org)
	if len(stored) != 2 || stored[0].Login != "bob" || stored[0].Email != email {
		t.Fatal("external email was not saved for the new user")
	}
}
