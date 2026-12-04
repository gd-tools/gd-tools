package nextcloud

import (
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteNextcloudUsesOrganizationList(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	addTestNextcloud(t, org)
	otherHost := resource.Server{HostName: "other", DomainName: org.Origin}
	org.Servers = append(org.Servers, otherHost)
	org.Nextclouds = append(org.Nextclouds, resource.Nextcloud{AppHeader: otherHost.NewAppHeader("other-cloud", org.Origin)})
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := executeNextcloudCommand(DeleteNextcloudCommand(org.Layout), "other-cloud.example.test"); err != nil {
			t.Fatal(err)
		}
		stored := readStoredNextclouds(t, org)
		if len(stored) != 1 || stored[0].FQDN() != testCloud {
			t.Fatal("expected only the instance on the selected server to remain")
		}
	}
}
