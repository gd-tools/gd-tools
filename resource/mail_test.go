package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadOrganizationLinksMailResources(t *testing.T) {

	lyt := layout.Test(t.TempDir())
	data := []byte(`{
		"origin": "example.test",
		"servers": [{
			"host_name": "mail", "domain_name": "example.test",
			"ssh_port": 22, "tls_port": 4711, "baseline": "noble-001"
		}],
		"domains": [
			{"dom_name": "other.test", "webmail": {"port": 8040}},
			{"dom_name": "example.test", "webmail": {"port": 8030}}
		],
		"accounts": [
			{"email":"new@example.test"},
			{"email":"alice@other.test"},
			{"email":"alice@example.test", "aliases": "help", "init_argon": "synthetic-hash"}
		]
	}`)
	if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
		t.Fatal(err)
	}

	if err := lyt.WriteFile(CurrentServerFile, []byte("mail.example.test\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		org, err := TryLoadOrganization(lyt)
		if err != nil {
			t.Fatal(err)
		}
		if len(org.Domains) != 2 || len(org.Accounts) != 3 || org.CurrentServer != "mail.example.test" {
			t.Fatal("unexpected domains, accounts or selection")
		}
		dom, _, err := org.FindDomain("example.test")
		if err != nil {
			t.Fatal(err)
		}
		if dom.Server != org.MailServer || dom.Organization != org || dom.Layout != lyt {
			t.Fatal("expected the selected domain to reference its organization and mail server")
		}
		if len(org.MailServer.AppDocks) != 2 || org.MailServer.AppDocks[0] != &dom.Webmail {
			t.Fatal("expected webmail ports to be registered on the mail server")
		}
		acct, _, err := org.FindAccount("alice@example.test")
		if err != nil {
			t.Fatal(err)
		}
		if acct.DomainName() != dom.DomName || acct.Domain != dom || acct.Server != org.MailServer || acct.Organization != org ||
			acct.InitArgon != "synthetic-hash" || acct.Address().Domain != dom.DomName {
			t.Fatal("expected the account to preserve its configuration and references")
		}
		if aliases := acct.AliasList(); len(aliases) != 1 || aliases[0] != "help@example.test" {
			t.Fatalf("unexpected aliases: %v", aliases)
		}
		if _, _, err := org.FindAccount("alice@other.test"); err != nil {
			t.Fatal(err)
		}
	}

	saved, err := lyt.ReadFile("organization.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"domains"`, `"accounts"`} {
		if bytes.Count(saved, []byte(field)) != 1 {
			t.Fatalf("expected one persisted %s list at organization level", field)
		}
	}
}

func TestLoadOrganizationRejectsInvalidMailReferencesWithoutSaving(t *testing.T) {
	for _, tt := range []struct {
		name   string
		fields string
		want   string
	}{
		{"unknown account domain", `"accounts": [{"email":"alice@other.test"}]`, "could not find domain"},
		{"duplicate account", `"domains": [{"dom_name": "example.test"}],
			"accounts": [{"email":"alice@example.test"}, {"email":"alice@example.test"}]`, "duplicate account"},
		{"duplicate domain", `"domains": [{"dom_name": "example.test"}, {"dom_name": "example.test"}]`, "duplicate domain"},
	} {
		t.Run(tt.name, func(t *testing.T) {

			lyt := layout.Test(t.TempDir())

			data := []byte(`{"origin": "example.test", "servers": [{
				"host_name": "mail", "domain_name": "example.test", "ssh_port": 22, "tls_port": 4711, "baseline": "noble-001"
			}],` + tt.fields + "}")
			if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
				t.Fatal(err)
			}
			if _, err := TryLoadOrganization(lyt); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			saved, err := lyt.ReadFile("organization.json")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(saved, data) {
				t.Fatal("failed load modified the organization file")
			}
		})
	}
}
