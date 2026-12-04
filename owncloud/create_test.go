package owncloud

import (
	"bytes"
	"io"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const testOwnCloud = "cloud.example.test"

func ownCloudTestOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),
		Origin: "example.test", MailHost: "mail",
		CurrentServer: "mail.example.test",
		Servers: []resource.Server{
			{HostName: "mail", DomainName: "example.test"},
			{HostName: "apps", DomainName: "example.test", AppDocks: []*resource.AppDock{{Port: resource.FirstPort}}},
		},
		AppUsers: []app.User{{Login: "admin"}, {Login: "editor"}},
	}
	org.CurrentServer = org.Servers[0].FQDN()
	resource.SetCurrentOrganization(org)
	return org, &output
}

func runOwnCloudCommand(cmd *cobra.Command, args ...string) error {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func storedOwnClouds(t *testing.T, org *resource.Organization) []resource.OwnCloud {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.OwnClouds
}

func createTestOwnCloud(t *testing.T, org *resource.Organization) {
	t.Helper()
	if err := runOwnCloudCommand(CreateOwnCloudCommand(org.Layout), "Cloud", "Example.Test", "--admin", "admin", "--server", org.Servers[1].FQDN()); err != nil {
		t.Fatal(err)
	}
}

func TestCreateOwnCloudPersistsOrganizationResource(t *testing.T) {
	org, _ := ownCloudTestOrganization(t)
	createTestOwnCloud(t, org)
	got := storedOwnClouds(t, org)
	if len(got) != 1 || got[0].FQDN() != testOwnCloud || got[0].ServerFQDN != org.Servers[1].FQDN() ||
		got[0].Port != resource.FirstPort+resource.PortStep || got[0].Version != baseline.DefaultVersion("owncloud") {
		t.Fatalf("unexpected stored ownCloud resources: %+v", got)
	}
	if org.CurrentServer != got[0].ServerFQDN {
		t.Fatalf("unexpected selection: %q", org.CurrentServer)
	}
	if err := runOwnCloudCommand(CreateOwnCloudCommand(org.Layout), "cloud", org.Origin, "--admin", "admin"); err == nil {
		t.Fatal("duplicate instance was accepted")
	}
}

func TestCreateOwnCloudRejectsUnknownHostingServer(t *testing.T) {
	org, _ := ownCloudTestOrganization(t)
	err := runOwnCloudCommand(CreateOwnCloudCommand(org.Layout), "cloud", org.Origin, "--admin", "admin", "--server", "unknown.example.test")
	if err == nil || len(org.OwnClouds) != 0 {
		t.Fatal("unknown server was accepted")
	}
}
