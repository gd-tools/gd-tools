package owncloud

import (
	"strings"
	"testing"
)

func TestUpdateOwnCloudConfiguration(t *testing.T) {
	org, _ := ownCloudTestOrganization(t)
	createTestOwnCloud(t, org)
	before := org.OwnClouds[0]
	if err := runOwnCloudCommand(UpdateOwnCloudCommand(org.Layout), testOwnCloud, "--provider", "hetzner", "--admin", "missing"); err == nil {
		t.Fatal("update accepted an unknown administrator")
	}
	if org.OwnClouds[0].Provider != before.Provider || storedOwnClouds(t, org)[0].Provider != before.Provider {
		t.Fatal("failed update changed the provider")
	}
	if err := runOwnCloudCommand(UpdateOwnCloudCommand(org.Layout), testOwnCloud, "--admin", "editor", "--provider", "hetzner"); err != nil {
		t.Fatal(err)
	}
	got := storedOwnClouds(t, org)[0]
	if got.Admin != "editor" || got.Provider != "hetzner" || got.Version != before.Version || got.ServerFQDN != before.ServerFQDN || got.Port != before.Port {
		t.Fatal("unexpected stored configuration")
	}
	if err := runOwnCloudCommand(UpdateOwnCloudCommand(org.Layout), testOwnCloud, "--version", before.Version); err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("error = %v, want unknown version flag", err)
	}
}
