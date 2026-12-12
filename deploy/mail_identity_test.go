package deploy

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

func TestAccountEmailProducesMailDeploymentData(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	const fixture = `{
		"reputations":[{"domain":"old.example.test"}], "origin":"example.test",
		"servers":[{"host_name":"mail","domain_name":"example.test","baseline":"noble-001","ssh_port":22,"tls_port":5320}],
		"domains":[{"dom_name":"example.test"},{"dom_name":"other.test"}],
		"accounts":[
			{"email":"zed@example.test","real_name":"Zed","is_admin":true,"password":"synthetic-z","init_argon":"hash-z","aliases":"help,info","quota":2,"created_at":10,"updated_at":20,"recovery":"zed@recovery.test"},
			{"email":"Alice@other.test","password":"synthetic-a","init_argon":"hash-a","aliases":"support"},
			{"email":"pat@other.test","locked":true,"init_argon":"hash-pat"}
		]
	}`
	if _, err := resource.SaveFile(lyt.FS, "organization.json", []byte(fixture)); err != nil {
		t.Fatal(err)
	}

	var saved []byte
	for run := range 2 {
		org, err := resource.TryLoadOrganization(lyt)
		if err != nil {
			t.Fatal(err)
		}
		current, err := lyt.ReadFile("organization.json")
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(current, []byte("reputations")) || bytes.Count(current, []byte(`"is_admin": false`)) != 2 {
			t.Fatal("unexpected legacy organization serialization")
		}
		if bytes.Contains(current, []byte(`"locked"`)) || bytes.Contains(current, []byte(`"quota"`)) {
			t.Fatal("obsolete account fields were persisted")
		}
		if run == 0 {
			saved = current
		} else if !bytes.Equal(current, saved) {
			t.Fatal("second load changed the serialized organization")
		}

		dctx := &DeployContext{Layout: lyt, Organization: org}
		mailboxes, err := postfixMailboxesRequest(dctx)
		if err != nil {
			t.Fatal(err)
		}
		aliases := postfixAliasesRequest(dctx)
		dovecot, err := dovecotDomainsRequest(dctx)
		if err != nil {
			t.Fatal(err)
		}

		if got := deploymentMap(t, mailboxes, lyt.EtcPath("postfix", "virtual_mailboxes")); !slices.Equal(got, []string{
			"Alice@other.test Alice@other.test/", "pat@other.test pat@other.test/", "zed@example.test zed@example.test/",
		}) {
			t.Errorf("mailboxes map = %v", got)
		}
		if got := deploymentMap(t, aliases, lyt.EtcPath("postfix", "virtual_aliases")); !slices.Equal(got, []string{
			"help@example.test zed@example.test", "info@example.test zed@example.test", "support@other.test Alice@other.test",
		}) {
			t.Errorf("aliases map = %v", got)
		}
		if got := dovecot.Credentials; !slices.Equal(got, []protocol.Credential{
			{Email: "Alice@other.test", Value: "hash-a"},
			{Email: "pat@other.test", Value: "hash-pat"},
			{Email: "zed@example.test", Value: "hash-z"},
		}) {
			t.Errorf("unexpected Dovecot credentials: %d entries", len(got))
		}

		for _, want := range []protocol.Mailbox{
			{Address: protocol.Address{Domain: "example.test", Local: "zed"}, RealName: "Zed", IsAdmin: true, Aliases: "help,info", Recovery: "zed@recovery.test"},
			{Address: protocol.Address{Domain: "other.test", Local: "Alice"}, Aliases: "support"},
			{Address: protocol.Address{Domain: "other.test", Local: "pat"}},
		} {
			dir := lyt.MailboxesPath(want.Address.Domain, want.Address.Local)
			if !slices.ContainsFunc(mailboxes.Directories, func(d protocol.Directory) bool { return d.Path == dir+"/Maildir" }) ||
				!slices.ContainsFunc(dovecot.Directories, func(d protocol.Directory) bool { return d.Path == dir+"/sieve" }) {
				t.Errorf("missing deployment directories for %s", want.Email())
			}
			data, err := json.MarshalIndent(want, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(mailboxes.Files, func(f protocol.File) bool {
				return f.Path == dir+"/mailbox.json" && bytes.Equal(f.Content, data)
			}) {
				t.Errorf("mailbox JSON differs for %s", want.Email())
			}
		}
	}
}

func deploymentMap(t *testing.T, req protocol.Request, path string) []string {
	t.Helper()
	for _, f := range req.Files {
		if f.Path == path {
			lines := strings.Split(strings.TrimSuffix(string(f.Content), "\n"), "\n")
			slices.Sort(lines)
			return lines
		}
	}
	t.Fatalf("missing deployment file %s", path)
	return nil
}

func TestPostfixAliasesPreservesOrderForDuplicateAlias(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{Accounts: []resource.Account{
		{Email: "a.b@example.test", Aliases: "shared"},
		{Email: "a@example.test", Aliases: "shared"},
	}}
	req := postfixAliasesRequest(&DeployContext{Layout: lyt, Organization: org})
	want := "shared@example.test a@example.test\nshared@example.test a.b@example.test\n"
	if len(req.Files) != 1 || string(req.Files[0].Content) != want {
		t.Fatal("Postfix alias map changed the order of duplicate keys")
	}
	if org.Accounts[0].Email != "a.b@example.test" {
		t.Fatal("rendering changed the persisted account ordering")
	}
}

func TestMailDeploymentUsesSharedDomainNames(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{Origin: "example.test", MailHost: "hub", WebmailHost: "inbox"}
	srv := &resource.Server{HostName: "hub", DomainName: org.Origin, IPv4Addr: "192.0.2.1", IPv6Addr: "2001:db8::1"}
	org.Domains = []resource.Domain{
		{Organization: org, Server: srv, DomName: org.Origin, Legacy: true, Alias: "transport"},
		{Organization: org, Server: srv, DomName: "other.test", Legacy: true, Alias: " IMAP. "},
	}

	var dnsOutput bytes.Buffer
	previous := ui.Default
	t.Cleanup(func() { ui.Default = previous })
	ui.Default = ui.New(&dnsOutput, io.Discard)
	dctx := &DeployContext{Layout: lyt, Organization: org, Server: srv, SkipDNS: true}
	if err := dnsMailServer(t.Context(), dctx); err != nil {
		t.Fatal(err)
	}
	for i := range org.Domains {
		dctx.Domain = &org.Domains[i]
		if err := webmailDNS(t.Context(), dctx); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{
		"(example.test) A for hub:", "(example.test) AAAA for hub:", "(example.test) TXT for hub:",
		"(other.test) CNAME for hub:", "(example.test) CNAME for inbox:", "(other.test) CNAME for inbox:",
		"(example.test) CNAME for transport:", "(example.test) CNAME for autoconfig:",
		"(example.test) CNAME for autodiscover:", "(example.test) CNAME for mta-sts:",
	} {
		if !strings.Contains(dnsOutput.String(), want) {
			t.Errorf("DNS plan omits %q", want)
		}
	}
	if strings.Count(dnsOutput.String(), "(other.test) CNAME for imap:") != 1 {
		t.Error("legacy imap name was not emitted exactly once")
	}

	req := postfixDomainsRequest(dctx)
	index := slices.IndexFunc(req.Files, func(f protocol.File) bool { return f.Path == lyt.EtcPath("postfix", "sni_maps") })
	if index < 0 {
		t.Fatal("missing Postfix SNI map")
	}
	if req.Files[index].Task != protocol.FileTaskWrite || req.Files[index].Service != lyt.LibStatePath("postfix") {
		t.Fatal("SNI map must be written before the agent builds its database")
	}
	sni := string(req.Files[index].Content)
	for _, tc := range []struct {
		index int
		want  []string
	}{
		{0, []string{"hub.example.test", "imap.example.test", "smtp.example.test", "transport.example.test"}},
		{1, []string{"hub.other.test", "imap.other.test", "smtp.other.test"}},
	} {
		dom := &org.Domains[tc.index]
		selfcare := string(render.Parse("selfcare/caddy", dom))
		var certNames []string
		for _, line := range strings.Split(selfcare, "\n") {
			if name, ok := strings.CutPrefix(line, protocol.CertSyncMail); ok {
				certNames = append(certNames, name)
			}
		}
		if !slices.Equal(certNames, tc.want) {
			t.Errorf("certificate names = %v, want %v", certNames, tc.want)
		}
		for _, fqdn := range tc.want {
			if strings.Count(selfcare, "\n"+fqdn+" {") != 1 ||
				strings.Count(sni, fqdn+" "+lyt.EtcPath("postfix", "tls", fqdn, "privkey.pem")+" ") != 1 {
				t.Errorf("Caddy or SNI does not use %q exactly once", fqdn)
			}
		}
		for _, template := range []string{"discovery/autoconfig.xml", "discovery/Autodiscover.xml"} {
			if data := string(render.Parse(template, dom)); !strings.Contains(data, ">hub."+dom.DomName+"<") ||
				strings.Contains(data, ">mail."+dom.DomName+"<") {
				t.Errorf("%s does not advertise the configured mail name", template)
			}
		}
		if site := string(render.Parse("webmail/caddy", dom)); !strings.Contains(site, "\ninbox."+dom.DomName+" {") {
			t.Errorf("webmail site does not use the configured name for %s", dom.DomName)
		}
		discovery := string(render.Parse("discovery/caddy", dom))
		for _, host := range []string{"autoconfig", "autodiscover", "mta-sts"} {
			if !strings.Contains(discovery, host+"."+dom.DomName) {
				t.Errorf("discovery site omits %s.%s", host, dom.DomName)
			}
		}
	}
}

func TestEmptyMailAccountDeployment(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	dctx := &DeployContext{Organization: &resource.Organization{Layout: lyt}, Layout: lyt}
	mboxes, err := postfixMailboxesRequest(dctx)
	if err != nil {
		t.Fatal(err)
	}
	aliases := postfixAliasesRequest(dctx)
	for _, req := range []protocol.Request{mboxes, aliases} {
		if len(req.Files) != 1 || req.Files[0].Task != protocol.FileTaskPostmap || len(req.Files[0].Content) != 0 {
			t.Fatal("missing empty Postfix map")
		}
	}
	req, err := dovecotDomainsRequest(dctx)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(req)
	if err != nil || !bytes.Contains(data, []byte(`"credentials":[]`)) {
		t.Fatal("empty Dovecot account list must be explicit")
	}
}
