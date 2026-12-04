package group

import (
	"testing"

	"github.com/gd-tools/gd-tools/app"
)

func TestShowGroupListsGroupsAndSelectsByName(t *testing.T) {
	org, output := testGroupOrganization(t)
	org.AppGroups = []app.Group{
		{Name: "editors", Members: []string{"alice", "bob"}},
		{Name: "staff", Members: []string{"carol"}},
	}
	if err := runGroupCommand(ShowGroupCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "editors: alice, bob\nstaff  : carol\n" {
		t.Fatalf("group list = %q", got)
	}
	output.Reset()
	if err := runGroupCommand(ShowGroupCommand(org.Layout), "staff"); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "staff: carol\n" {
		t.Fatalf("group detail = %q", got)
	}
	requireGroupError(t, runGroupCommand(ShowGroupCommand(org.Layout), "unknown"), "could not find group")
}
