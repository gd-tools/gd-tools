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

func TestProtectedDomainAccounts(t *testing.T) {
	org, _ := testAccountOrganization(t)
	org.Domains[0].AdminLocal = "chief"
	org.Domains = append(org.Domains, resource.Domain{DomName: "other.test", AdminLocal: "owner"})
	org.RelayLocal = "outgoing"
	org.Accounts = []resource.Account{
		{Email: "chief@example.test", IsAdmin: true},
		{Email: "owner@other.test", IsAdmin: true},
		{Email: "outgoing@example.test"},
		{Email: "outgoing@other.test", IsAdmin: true},
	}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	before, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, acct := range org.Accounts[:3] {
		requireAccountError(t, runAccountCommand(DeleteAccountCommand(org.Layout), acct.Email), "cannot delete")
		if acct.IsAdmin {
			requireAccountError(t, runAccountCommand(UpdateAccountCommand(org.Layout), acct.Email, "--is-admin=false"), "cannot revoke")
		}
	}
	after, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil || string(before) != string(after) || len(org.Accounts) != 4 {
		t.Fatal("protected accounts changed")
	}
	if err := runAccountCommand(DeleteAccountCommand(org.Layout), "outgoing@other.test"); err != nil {
		t.Fatal(err)
	}
	if len(org.Accounts) != 3 {
		t.Fatal("ordinary Selfcare administrator was not removed")
	}
}
