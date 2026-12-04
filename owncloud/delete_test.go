package owncloud

import (
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteOwnCloudClearsSelectedInstance(t *testing.T) {
	org, _ := ownCloudTestOrganization(t)
	createTestOwnCloud(t, org)
	org.OwnClouds = append(org.OwnClouds, resource.OwnCloud{AppHeader: org.Servers[0].NewAppHeader("other", org.Origin)})
	for range 2 {
		if err := runOwnCloudCommand(DeleteOwnCloudCommand(org.Layout), testOwnCloud); err != nil {
			t.Fatal(err)
		}
		got := storedOwnClouds(t, org)
		if len(got) != 1 || got[0].FQDN() != "other.example.test" {
			t.Fatalf("unexpected remaining instances: %+v", got)
		}
		if org.CurrentServer != org.Servers[1].FQDN() {
			t.Fatalf("unexpected selection after deletion: %q", org.CurrentServer)
		}
	}
}
