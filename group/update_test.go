package group

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/app"
)

func TestUpdateGroupReplacesMembers(t *testing.T) {
	org, _ := testGroupOrganization(t)
	original := []string{"alice", "bob"}
	org.AppGroups = []app.Group{{Name: "staff", Members: original, UpdatedAt: 1}}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"staff"}, "at least 2 arg"},
		{[]string{"staff", "carol", "unknown"}, "could not find user"},
		{[]string{"unknown", "carol"}, "could not find group"},
	} {
		requireGroupError(t, runGroupCommand(UpdateGroupCommand(org.Layout), tt.args...), tt.want)
	}
	if err := runGroupCommand(UpdateGroupCommand(org.Layout), "staff", "bob", "alice", "bob"); err != nil {
		t.Fatal(err)
	}
	stored := readStoredGroups(t, org)[0]
	if !slices.Equal(stored.Members, original) || stored.UpdatedAt != 1 || org.AppGroups[0].UpdatedAt != 1 {
		t.Fatal("unchanged membership was modified")
	}
	if err := runGroupCommand(UpdateGroupCommand(org.Layout), "staff", "carol"); err != nil {
		t.Fatal(err)
	}
	stored = readStoredGroups(t, org)[0]
	if !slices.Equal(stored.Members, []string{"carol"}) || stored.UpdatedAt <= 1 {
		t.Fatal("new membership was not saved")
	}
}
