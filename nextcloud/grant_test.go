package nextcloud

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
)

func TestCreateNextGrant(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Folders = []string{"Files", "Reports"}
	for _, grant := range []protocol.NextGrant{
		{Folder: "Reports", Group: "staff"}, {Folder: "Files", Group: "staff"}, {Folder: "Files", Group: "editors"},
	} {
		if err := executeNextcloudCommand(CreateNextGrantCommand(org.Layout), testCloud, grant.Folder, grant.Group); err != nil {
			t.Fatal(err)
		}
	}
	requireNextcloudError(t, executeNextcloudCommand(CreateNextGrantCommand(org.Layout), testCloud, "Files", "staff"), "already has access")
	want := []protocol.NextGrant{
		{Folder: "Files", Group: "editors"}, {Folder: "Files", Group: "staff"}, {Folder: "Reports", Group: "staff"},
	}
	if got := readStoredNextclouds(t, org)[0].Grants; !slices.Equal(got, want) {
		t.Fatalf("stored grants = %v, want %v", got, want)
	}
}

func TestCreateNextGrantRejectsInvalidArguments(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Folders = []string{"Files"}
	for _, tt := range []struct {
		folder, group, want string
	}{
		{" ", "staff", "Nextcloud folder name must not be empty"},
		{"Files", "", "group name must not be empty"},
		{"Missing", "staff", "folder \"Missing\" not found"},
		{"Files", "missing", "group \"missing\" not found"},
	} {
		requireNextcloudError(t, executeNextcloudCommand(CreateNextGrantCommand(org.Layout), testCloud, tt.folder, tt.group), tt.want)
	}
	if len(nxt.Grants) != 0 || len(readStoredNextclouds(t, org)[0].Grants) != 0 {
		t.Fatal("invalid grants changed the instance")
	}
}
