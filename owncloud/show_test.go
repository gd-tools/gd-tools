package owncloud

import (
	"strings"
	"testing"
)

func TestShowOwnCloudListsAndDisplaysInstance(t *testing.T) {
	org, output := ownCloudTestOrganization(t)
	createTestOwnCloud(t, org)
	output.Reset()
	if err := runOwnCloudCommand(ShowOwnCloudCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "ownCloud: "+testOwnCloud+" ("+org.Servers[1].FQDN()+")\n"; got != want {
		t.Fatalf("list output = %q, want %q", got, want)
	}
	output.Reset()
	if err := runOwnCloudCommand(ShowOwnCloudCommand(org.Layout), testOwnCloud); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{testOwnCloud, org.Servers[1].FQDN(), "Admin:         admin", org.OwnClouds[0].Version} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("detail output omits %q", want)
		}
	}
}
