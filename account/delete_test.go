package account

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteAccountUsesOrganizationList(t *testing.T) {

	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{
		Layout: lyt, Origin: "example.test", MailHost: "mail", WebmailHost: "webmail",

		Domains: []resource.Domain{{DomName: "example.test"}, {DomName: "other.test"}},
		Accounts: []resource.Account{
			{Email: "alice@example.test"},
			{Email: "alice@other.test"},
		},
	}
	previous := resource.GetCurrentOrganization()
	resource.SetCurrentOrganization(org)
	t.Cleanup(func() { resource.SetCurrentOrganization(previous) })
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}

	cmd := DeleteAccountCommand(lyt)
	cmd.SetArgs([]string{"alice@other.test"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var saved resource.Organization
	if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Accounts) != 1 || saved.Accounts[0].Email != "alice@example.test" || len(saved.Domains) != 2 {
		t.Fatal("deleting an account changed the wrong resource")
	}
}
