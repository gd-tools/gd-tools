package group

import (
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteGroupProtectsGrantsAndRetainsUsers(t *testing.T) {
	org, _ := testGroupOrganization(t)
	org.AppGroups = []app.Group{{Name: "staff", Members: []string{"alice"}}, {Name: "editors", Members: []string{"bob"}}}
	header := resource.AppHeader{HostName: "cloud", DomainName: "example.test"}
	org.Nextclouds = []resource.Nextcloud{{AppHeader: header, Grants: []protocol.NextGrant{{Folder: "Shared", Group: "staff"}}}}
	org.OwnClouds = []resource.OwnCloud{{AppHeader: header, Grants: []resource.OwnCloudGrant{{Space: "Shared", Group: "staff"}}}}
	requireGroupError(t, runGroupCommand(DeleteGroupCommand(org.Layout), "staff"), "used by Nextcloud")
	org.Nextclouds = nil
	requireGroupError(t, runGroupCommand(DeleteGroupCommand(org.Layout), "staff"), "used by ownCloud")
	for range 2 {
		if err := runGroupCommand(DeleteGroupCommand(org.Layout), "editors"); err != nil {
			t.Fatal(err)
		}
	}
	if stored := readStoredGroups(t, org); len(stored) != 1 || stored[0].Name != "staff" || len(org.AppUsers) != 3 {
		t.Fatal("delete removed a protected group or user")
	}
}
