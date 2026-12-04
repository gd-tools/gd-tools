package domain

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestShowDomainDisplaysPublicMailSettings(t *testing.T) {
	org, out := testDomainCommands(t)
	org.Domains[1].Server = &resource.Server{IPv4Addr: "192.0.2.10"}
	org.Domains[1].AdminPswd = "synthetic-admin-secret"
	org.Domains[1].DKIMs = []resource.DKIM{{Selector: "local", PrivKey: []byte("synthetic-dkim-secret")}}
	org.Accounts = []resource.Account{
		{Email: "user@other.test", Password: "synthetic-account-secret"},
		{Email: "admin@" + org.Origin},
	}
	if err := executeDomain(ShowDomainCommand(org.Layout), "OTHER.TEST."); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"other.test", "mail.example.test", "ip4:192.0.2.10", "DKIM:         local", "user@other.test"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("details omitted %q", want)
		}
	}
	if strings.Contains(out.String(), "synthetic-") || strings.Contains(out.String(), "admin@example.test") {
		t.Fatal("details exposed credentials or an account from another domain")
	}
}

func TestShowDomainOverviewGroupsAccountsByEmail(t *testing.T) {
	org, out := testDomainCommands(t)
	org.Domains = []resource.Domain{{DomName: "other.test"}, {DomName: "example.test"}, {DomName: "empty.test"}}
	org.Accounts = []resource.Account{
		{Email: "zulu@example.test", Aliases: "alias", Domain: &org.Domains[0]},
		{Email: "alpha@other.test"},
		{Email: "alpha@example.test"},
	}
	org.MailServer = &resource.Server{HostName: "mail", DomainName: "example.test"}
	if err := org.SaveCurrentServer("apps.example.test"); err != nil {
		t.Fatal(err)
	}
	if err := executeDomain(ShowDomainCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	const want = "Domain: empty.test\n\nDomain: example.test\n  alpha@example.test\n  zulu@example.test\n\nDomain: other.test\n  alpha@other.test\n"
	if got := out.String(); got != want {
		t.Errorf("overview = %q, want %q", got, want)
	}
	selection, err := org.Layout.ReadFile(resource.CurrentServerFile)
	if err != nil || string(selection) != "apps.example.test\n" || org.CurrentServer != "apps.example.test" {
		t.Fatalf("overview changed server selection: %q, %v", selection, err)
	}
}
