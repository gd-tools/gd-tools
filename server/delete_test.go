package server

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteServerProtectsMailServerAndHostedResources(t *testing.T) {
	org, _ := testServerOrganization(t)
	createTestServer(t, org, "mail")
	createTestServer(t, org, "apps")
	name := org.CurrentServer
	header := resource.AppHeader{HostName: "cloud", DomainName: org.Origin, ServerFQDN: name}
	if err := executeServer(DeleteServerCommand(org.Layout), org.MailFQDN()); err == nil || !strings.Contains(err.Error(), "mail server") {
		t.Errorf("delete mail server = %v", err)
	}
	for _, tc := range []struct {
		add, clear func()
	}{
		{func() { org.Nextclouds = []resource.Nextcloud{{AppHeader: header}} }, func() { org.Nextclouds = nil }},
		{func() { org.OwnClouds = []resource.OwnCloud{{AppHeader: header}} }, func() { org.OwnClouds = nil }},
		{func() { org.WordPresses = []resource.WordPress{{AppHeader: header}} }, func() { org.WordPresses = nil }},
		{func() { org.Redirects = []resource.Redirect{{AppHeader: header}} }, func() { org.Redirects = nil }},
	} {
		tc.add()
		err := executeServer(DeleteServerCommand(org.Layout), name)
		if err == nil || !strings.Contains(err.Error(), "still hosts") || len(org.Servers) != 2 {
			t.Errorf("delete hosted server = %v", err)
		}
		tc.clear()
	}
	for range 2 {
		if err := executeServer(DeleteServerCommand(org.Layout), name); err != nil {
			t.Fatal(err)
		}
	}
	if saved := storedServers(t, org); len(saved) != 1 || saved[0].FQDN() != org.MailFQDN() ||
		org.CurrentServer != "" {
		t.Fatal("expected only the mail server and no active server selection")
	}
}
