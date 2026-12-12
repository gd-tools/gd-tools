package domain

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
)

func TestCreatePrimaryDomainStoresAccountsAtOrganizationLevel(t *testing.T) {

	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{
		Layout: lyt,

		Origin:      "example.test",
		MailHost:    "mail",
		WebmailHost: "webmail",
		AdminLocal:  "admin",
		AdminPswd:   "synthetic-admin-password",
		RelayLocal:  "relay",
		RelayPswd:   "synthetic-relay-password",
		Servers:     []resource.Server{{HostName: "mail", DomainName: "example.test"}},
	}
	org.MailServer = &org.Servers[0]
	previous := resource.GetCurrentOrganization()
	resource.SetCurrentOrganization(org)
	t.Cleanup(func() { resource.SetCurrentOrganization(previous) })

	cmd := CreateDomainCommand(lyt)
	cmd.SetArgs([]string{"example.test"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var saved resource.Organization
	if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Domains) != 1 || saved.Domains[0].DomName != "example.test" {
		t.Fatal("expected the domain to be stored directly in the organization")
	}
	if len(saved.Accounts) != 2 || saved.Accounts[0].Email != "admin@example.test" ||
		!saved.Accounts[0].IsAdmin || saved.Accounts[1].Email != "relay@example.test" || saved.Accounts[1].IsAdmin {
		t.Fatal("expected the admin and relay accounts at organization level")
	}
	cmd = CreateDomainCommand(lyt)
	cmd.SetArgs([]string{"other.test", "--admin-local", "owner"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var updated resource.Organization
	if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &updated); err != nil {
		t.Fatal(err)
	}
	admin, _, err := updated.FindAccount("owner@other.test")
	if err != nil || !admin.IsAdmin || len(updated.Accounts) != 3 {
		t.Fatal("secondary domain must get its own administrator and no relay")
	}
}
