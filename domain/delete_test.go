package domain

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testDomainCommands(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	oldOrg, oldUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(oldOrg)
		ui.Default = oldUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()), Origin: "example.test", MailHost: "mail", WebmailHost: "webmail",
		Domains: []resource.Domain{{DomName: "example.test"}, {DomName: "other.test"}},
	}
	resource.SetCurrentOrganization(org)
	var out bytes.Buffer
	ui.Default = ui.New(&out, io.Discard)
	return org, &out
}

func executeDomain(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func TestDeleteDomainProtectsPrimaryAndAccounts(t *testing.T) {
	org, _ := testDomainCommands(t)
	org.Accounts = []resource.Account{{Email: "user@other.test"}}
	for _, tc := range []struct{ name, want string }{
		{"EXAMPLE.TEST.", "primary domain"},
		{"other.test", "user@other.test"},
	} {
		err := executeDomain(DeleteDomainCommand(org.Layout), tc.name)
		if err == nil || !strings.Contains(err.Error(), tc.want) || len(org.Domains) != 2 {
			t.Errorf("delete %q = %v, want %q and unchanged domains", tc.name, err, tc.want)
		}
	}
	org.Accounts = nil
	for range 2 {
		if err := executeDomain(DeleteDomainCommand(org.Layout), "OTHER.TEST."); err != nil {
			t.Fatal(err)
		}
	}
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Domains) != 1 || stored.Domains[0].DomName != org.Origin {
		t.Fatal("expected only the primary domain")
	}
}

func TestDeleteEmptyOriginPreservesWorkspace(t *testing.T) {
	org, _ := testDomainCommands(t)
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	before, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := executeDomain(DeleteDomainCommand(org.Layout), org.Origin); err == nil || !strings.Contains(err.Error(), "primary domain") {
		t.Fatalf("delete origin: %v", err)
	}
	after, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil || !bytes.Equal(before, after) || len(org.Domains) != 2 {
		t.Fatal("origin deletion changed the workspace")
	}
}
