package user

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
)

func TestShowUserListsUsersAndShowsSelectedLogin(t *testing.T) {
	org, output := testUserOrganization(t)
	org.AppUsers = []app.User{
		{Login: "alice", FirstName: "Alice", LastName: "Example", Email: "alice@example.test", Password: "synthetic-password"},
		{Login: "bob"},
	}
	if err := runUserCommand(ShowUserCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Login:       alice\n", "Login:       bob\n"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("list output is missing %q", want)
		}
	}

	output.Reset()
	if err := runUserCommand(ShowUserCommand(org.Layout), "alice"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Full name:   Alice Example\n", "Email:       alice@example.test\n", "Password:    ***\n"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("detail output is missing %q", want)
		}
	}
	if strings.Contains(output.String(), "Login:       bob") || strings.Contains(output.String(), org.AppUsers[0].Password) {
		t.Fatal("detail output includes another user or reveals the password")
	}

	requireUserError(t, runUserCommand(ShowUserCommand(org.Layout), "missing"), "could not find user")
}
