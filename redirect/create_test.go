package redirect

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func redirectTestOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()), Origin: "example.test",
		Servers: []resource.Server{
			{HostName: "apps", DomainName: "example.test"},
			{HostName: "other", DomainName: "example.test"},
		},
	}
	org.CurrentServer = org.Servers[0].FQDN()
	resource.SetCurrentOrganization(org)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func executeRedirect(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func storedRedirects(t *testing.T, org *resource.Organization) []resource.Redirect {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.Redirects
}

func TestCreateRedirectStoresHostingServer(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	org.Provider = "cloudflare"
	for _, args := range [][]string{
		{"WWW", "Example.Test", "--target", "destination.example.test/path"},
		{"api", "example.test", "--target", "http://destination.example.test/api", "--server", org.Servers[1].FQDN()},
	} {
		if err := executeRedirect(CreateRedirectCommand(org.Layout), args...); err != nil {
			t.Fatal(err)
		}
	}
	stored := storedRedirects(t, org)
	if len(stored) != 2 {
		t.Fatalf("stored %d redirects, want 2", len(stored))
	}
	if got := stored[0]; got.FQDN() != "api.example.test" || got.ServerFQDN != org.Servers[1].FQDN() || got.Target != "http://destination.example.test/api" || got.Port != 0 {
		t.Errorf("unexpected explicit redirect: %+v", got)
	}
	if got := stored[1]; got.FQDN() != "www.example.test" || got.ServerFQDN != org.Servers[0].FQDN() || got.Target != "https://destination.example.test/path" || !got.IsWWW() || got.Provider != "cloudflare" {
		t.Errorf("unexpected default redirect: %+v", got)
	}
	if org.CurrentServer != org.Servers[1].FQDN() || org.Redirects[0].Server != &org.Servers[1] {
		t.Fatal("unexpected current or assigned server")
	}
}

func TestCreateRedirectRejectsInvalidInput(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	if err := executeRedirect(CreateRedirectCommand(org.Layout), "existing", org.Origin, "--target", "destination.example.test"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"", org.Origin}, "empty"},
		{[]string{"new", org.Origin, "--target", " "}, "target must not be empty"},
		{[]string{"new", org.Origin, "--server", "missing.example.test"}, "could not find server"},
		{[]string{"existing", org.Origin, "--target", "other.example.test"}, "exists already"},
	} {
		err := executeRedirect(CreateRedirectCommand(org.Layout), tc.args...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("create %q error = %v, want %q", tc.args, err, tc.want)
		}
	}
	if got := storedRedirects(t, org); len(got) != 1 || got[0].FQDN() != "existing.example.test" {
		t.Fatalf("invalid input changed stored redirects: %+v", got)
	}
}

func TestCreateRedirectCompletesServers(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	cmd := CreateRedirectCommand(org.Layout)
	complete, ok := cmd.GetFlagCompletionFunc(Server.Name)
	if !ok {
		t.Fatal("missing server completion")
	}
	if got, directive := complete(cmd, nil, "oth"); !slices.Equal(got, []string{"other.example.test"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("completion = %v, %v", got, directive)
	}
}

func TestCreateRedirectRejectsAppNameWithoutChangingWorkspace(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	org.Nextclouds = []resource.Nextcloud{{AppHeader: resource.AppHeader{
		HostName: "cloud", DomainName: org.Origin, ServerFQDN: org.Servers[0].FQDN(),
	}}}
	selected := org.Servers[0].FQDN()
	if err := org.SaveOrganizationForServer(selected); err != nil {
		t.Fatal(err)
	}
	before, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	err = executeRedirect(CreateRedirectCommand(org.Layout), "cloud", org.Origin, "--target", "target.example.test", "--server", org.Servers[1].FQDN())
	if err == nil || !strings.Contains(err.Error(), "cloud.example.test") ||
		!strings.Contains(err.Error(), "Nextcloud") || !strings.Contains(err.Error(), "Redirect") {
		t.Fatalf("unexpected collision error: %v", err)
	}
	if len(org.Redirects) != 0 || org.CurrentServer != selected {
		t.Fatal("rejected create changed the organization in memory")
	}
	if after, err := org.Layout.ReadFile(resource.OrganizationFile); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("rejected create changed organization.json: %v", err)
	}
	if data, err := org.Layout.ReadFile(resource.CurrentServerFile); err != nil || string(data) != selected+"\n" {
		t.Fatalf("rejected create changed the current server: %v", err)
	}
}
