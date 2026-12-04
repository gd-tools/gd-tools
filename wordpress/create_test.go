package wordpress

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const testSite = "blog.example.test"

func testOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	oldOrg, oldUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(oldOrg)
		ui.Default = oldUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),
		Origin: "example.test", Language: "de", Region: "DE",
		Servers: []resource.Server{
			{HostName: "apps", DomainName: "example.test"},
			{HostName: "other", DomainName: "example.test", AppDocks: []*resource.AppDock{{Port: resource.FirstPort}}},
		},
		AppUsers: []app.User{{Login: "admin"}, {Login: "editor"}},
	}
	org.CurrentServer = org.Servers[0].FQDN()
	resource.SetCurrentOrganization(org)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func executeWordPress(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func storedWordPresses(t *testing.T, org *resource.Organization) []resource.WordPress {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.WordPresses
}

func createTestSite(t *testing.T, org *resource.Organization, flags ...string) {
	t.Helper()
	args := append([]string{"Blog", org.Origin, "--admin", "admin"}, flags...)
	if err := executeWordPress(CreateWordPressCommand(org.Layout), args...); err != nil {
		t.Fatal(err)
	}
}

func TestCreateWordPressUsesHostingServer(t *testing.T) {
	org, _ := testOrganization(t)
	host := org.Servers[1].FQDN()
	createTestSite(t, org, "--server", host)
	stored := storedWordPresses(t, org)
	if len(stored) != 1 {
		t.Fatalf("got %d sites, want 1", len(stored))
	}
	wpr := stored[0]
	if wpr.FQDN() != testSite || wpr.ServerFQDN != host || wpr.Port != resource.FirstPort+resource.PortStep ||
		wpr.Version != baseline.DefaultVersion("wordpress") || wpr.Admin != "admin" || wpr.Locale() != "de_DE" {
		t.Fatal("unexpected WordPress identity, host, port, version or locale")
	}
	if len(wpr.Password) != 20 || len(wpr.Salt) != 30 {
		t.Fatal("generated WordPress credentials have unexpected lengths")
	}
	if org.CurrentServer != host {
		t.Errorf("unexpected stored selection: %q", org.CurrentServer)
	}
}

func TestCreateWordPressRejectsInvalidConfiguration(t *testing.T) {
	org, _ := testOrganization(t)
	for _, tc := range []struct {
		flag, value, want string
	}{
		{"--admin", "missing", "could not find user"},
		{"--server", "missing.example.test", "could not find server"},
		{"--version", "unknown", "could not find release"},
		{"--password", " ", "password must not be empty"},
		{"--salt", "", "salt must not be empty"},
	} {
		err := executeWordPress(CreateWordPressCommand(org.Layout), "blog", org.Origin, "--admin", "admin", tc.flag, tc.value)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s returned %v, want %q", tc.flag, err, tc.want)
		}
	}
	if len(org.WordPresses) != 0 {
		t.Fatal("invalid configuration created an instance")
	}

	createTestSite(t, org)
	if org.WordPresses[0].ServerFQDN != org.Servers[0].FQDN() {
		t.Fatal("create did not default to the currently selected server")
	}
	err := executeWordPress(CreateWordPressCommand(org.Layout), "blog", org.Origin, "--server", org.Servers[1].FQDN())
	if err == nil || !strings.Contains(err.Error(), "exists already") {
		t.Errorf("duplicate WordPress returned %v", err)
	}
}
