package user

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/group"
)

func TestDeleteUserRequiresRemovalFromEveryGroup(t *testing.T) {
	org, _ := testUserOrganization(t)
	org.AppUsers = []app.User{{Login: "alice"}, {Login: "bob"}}
	org.AppGroups = []app.Group{
		{Name: "editors", Members: []string{"alice", "bob"}},
		{Name: "staff", Members: []string{"alice", "bob"}},
	}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"editors", "staff"} {
		err := runUserCommand(DeleteUserCommand(org.Layout), "alice")
		requireUserError(t, err, "still a member of group "+`"`+name+`"`)
		if got := readStoredUsers(t, org); len(got) != 2 || got[0].Login != "alice" || len(org.AppUsers) != 2 {
			t.Fatal("blocked deletion changed the users")
		}
		if err := runUserCommand(group.UpdateGroupCommand(org.Layout), name, "bob"); err != nil {
			t.Fatal(err)
		}
	}
	requireUserError(t, runUserCommand(DeleteUserCommand(org.Layout), " "), "user login must not be empty")
	requireUserError(t, runUserCommand(DeleteUserCommand(org.Layout), "unknown"), "could not find user")
	if err := runUserCommand(DeleteUserCommand(org.Layout), "alice"); err != nil {
		t.Fatal(err)
	}
	if got := readStoredUsers(t, org); len(got) != 1 || got[0].Login != "bob" {
		t.Fatal("expected only bob to remain")
	}
	for _, grp := range org.AppGroups {
		if !slices.Equal(grp.Members, []string{"bob"}) {
			t.Fatalf("unexpected members in group %q", grp.Name)
		}
	}
}
