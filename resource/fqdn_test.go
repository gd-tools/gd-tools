package resource

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
)

func fqdnTestOrganization() Organization {
	return Organization{
		Origin:      "example.test",
		MailHost:    "hub",
		WebmailHost: "inbox",
		Servers: []Server{
			{HostName: "hub", DomainName: "example.test"},
			{HostName: "apps", DomainName: "hosting.test"},
		},
		Domains: []Domain{{DomName: "example.test", Legacy: true, Alias: " IMAP. ", CAA: "letsencrypt.org"}},
	}
}

func requireFQDNConflict(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a name conflict")
	}
	for _, text := range want {
		if !strings.Contains(err.Error(), text) {
			t.Errorf("error %q omits %q", err, text)
		}
	}
}

func TestValidateServiceFQDNsRejectsCompetingApps(t *testing.T) {
	types := []struct {
		name string
		add  func(*Organization, AppHeader)
	}{
		{"Nextcloud", func(org *Organization, h AppHeader) { org.Nextclouds = []Nextcloud{{AppHeader: h}} }},
		{"ownCloud", func(org *Organization, h AppHeader) { org.OwnClouds = []OwnCloud{{AppHeader: h}} }},
		{"WordPress", func(org *Organization, h AppHeader) { org.WordPresses = []WordPress{{AppHeader: h}} }},
		{"Redirect", func(org *Organization, h AppHeader) { org.Redirects = []Redirect{{AppHeader: h}} }},
	}
	for i, first := range types {
		for _, second := range types[i+1:] {
			t.Run(first.name+"/"+second.name, func(t *testing.T) {
				org := fqdnTestOrganization()
				first.add(&org, AppHeader{HostName: "cloud.hessen", DomainName: "example.test", ServerFQDN: org.Servers[0].FQDN()})
				second.add(&org, AppHeader{HostName: "Cloud", DomainName: "HESSEN.example.test.", ServerFQDN: org.Servers[1].FQDN()})
				requireFQDNConflict(t, org.ValidateServiceFQDNs(), "cloud.hessen.example.test", first.name, second.name)
			})
		}
	}
}

func TestValidateServiceFQDNsIncludesGeneratedNames(t *testing.T) {
	for _, tc := range []struct {
		host  string
		owner string
	}{
		{"hub", "Server"},
		{"inbox", "webmail"},
		{"imap", "mail alias"},
		{"autodiscover", "discovery"},
		{"transport", "mail alias"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			org := fqdnTestOrganization()
			org.Domains[0].Alias = "transport"
			org.Nextclouds = []Nextcloud{{AppHeader: AppHeader{HostName: tc.host, DomainName: org.Origin}}}
			requireFQDNConflict(t, org.ValidateServiceFQDNs(), tc.host+".example.test", tc.owner, "Nextcloud")
		})
	}

	t.Run("website apex", func(t *testing.T) {
		org := fqdnTestOrganization()
		org.WordPresses = []WordPress{{AppHeader: AppHeader{HostName: "www", DomainName: org.Origin}}}
		org.Redirects = []Redirect{{AppHeader: AppHeader{DomainName: org.Origin}}}
		requireFQDNConflict(t, org.ValidateServiceFQDNs(), org.Origin, "WordPress", "Redirect")
	})
}

func TestValidateFQDNsAllowsSharedInfrastructure(t *testing.T) {
	org := fqdnTestOrganization()
	host := org.Servers[1].FQDN()
	org.Domains = append(org.Domains, Domain{DomName: "other.test", Alias: "transport"})
	org.Nextclouds = []Nextcloud{{AppHeader: AppHeader{HostName: "cloud", DomainName: org.Origin, ServerFQDN: host}}}
	org.WordPresses = []WordPress{{AppHeader: AppHeader{HostName: "www", DomainName: org.Origin, ServerFQDN: host}}}
	org.Redirects = []Redirect{{
		AppHeader: AppHeader{HostName: "link", DomainName: org.Origin, ServerFQDN: host},
		Target:    "https://cloud.example.test",
	}}
	org.Domains[0].MX = "10:" + org.MailFQDN()
	org.Domains[0].Includes = org.MailFQDN()
	org.CurrentServer = host

	if err := org.ValidateFQDNs(); err != nil {
		t.Fatal(err)
	}
	for _, dom := range org.Domains {
		if dom.Organization != nil {
			t.Fatal("validation mutated the organization")
		}
	}
}

func TestValidateDNSClaimsRejectsCompetingRecords(t *testing.T) {
	t.Run("CNAME against apex records", func(t *testing.T) {
		org := fqdnTestOrganization()
		org.Domains = append(org.Domains, Domain{DomName: "cloud.example.test"})
		org.Nextclouds = []Nextcloud{{AppHeader: AppHeader{HostName: "cloud", DomainName: org.Origin}}}
		requireFQDNConflict(t, org.ValidateDNSClaims(), "cloud.example.test", "Domain", "Nextcloud", "MX", "CNAME")
	})
	t.Run("duplicate DKIM selector", func(t *testing.T) {
		org := fqdnTestOrganization()
		org.Domains[0].DKIMs = []DKIM{{Selector: "key"}, {Selector: "KEY", CNAME: "provider.test"}}
		requireFQDNConflict(t, org.ValidateDNSClaims(), "key._domainkey.example.test", "DKIM entry 1", "DKIM entry 2", "TXT", "CNAME")
	})
	t.Run("competing address records", func(t *testing.T) {
		org := fqdnTestOrganization()
		org.Servers = append(org.Servers, Server{HostName: "blog", DomainName: "example.test"})
		org.WordPresses = []WordPress{{AppHeader: AppHeader{HostName: "www", DomainName: "blog.example.test"}}}
		requireFQDNConflict(t, org.ValidateDNSClaims(), "blog.example.test", "Server", "WordPress", "(A)")
	})
	t.Run("explicit DNS apex alias", func(t *testing.T) {
		org := fqdnTestOrganization()
		org.Domains[0].Alias = "@"
		requireFQDNConflict(t, org.ValidateDNSClaims(), org.Origin, "CNAME", "MX", "Domain")
	})
}

func TestValidateCaddySitePathsChecksFilenamesPerServer(t *testing.T) {
	org := fqdnTestOrganization()
	org.Redirects = []Redirect{{AppHeader: AppHeader{HostName: "hub", DomainName: "example.test-discovery", ServerFQDN: org.MailFQDN()}}}
	requireFQDNConflict(t, org.ValidateCaddySitePaths(), "hub.example.test-discovery.caddy", org.MailFQDN(), "discovery", "Redirect")
	org.Redirects[0].ServerFQDN = org.Servers[1].FQDN()
	if err := org.ValidateFQDNs(); err != nil {
		t.Fatalf("same filename on separate servers was rejected: %v", err)
	}

	org.WebmailHost = "selfcare"
	requireFQDNConflict(t, org.ValidateCaddySitePaths(), "hub.example.test-selfcare.caddy", "selfcare for Domain", "webmail for Domain")
}

func TestOrganizationLoadAndSaveRejectConflictsWithoutWriting(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	const data = `{
	  "origin":"example.test",
	  "servers":[{"host_name":"mail","domain_name":"example.test","ssh_port":22,"tls_port":5320,"baseline":"noble-001"}],
	  "nextclouds":[{"host_name":"cloud","domain_name":"example.test","server_fqdn":"mail.example.test","port":8040}],
	  "redirects":[{"host_name":"cloud","domain_name":"example.test","server_fqdn":"mail.example.test"}]
	}`
	if err := lyt.WriteFile(OrganizationFile, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, loader := range []func(*layout.Layout) (*Organization, error){TryLoadOrganization, TryLoadOrganizationReadOnly} {
		org, err := loader(lyt)
		requireFQDNConflict(t, err, "cloud.example.test", "Nextcloud", "Redirect")
		if org != nil {
			t.Fatal("loaded an organization with conflicting names")
		}
	}

	org := fqdnTestOrganization()
	org.Layout = lyt
	org.Redirects = []Redirect{{AppHeader: AppHeader{HostName: "hub", DomainName: org.Origin}}}
	requireFQDNConflict(t, org.SaveOrganizationForServer(org.MailFQDN()), "hub.example.test", "Server", "Redirect")
	if got, err := lyt.ReadFile(OrganizationFile); err != nil || string(got) != data {
		t.Fatalf("rejected operation changed organization.json: %v", err)
	}
	if exists, err := lyt.Exists(CurrentServerFile); err != nil || exists {
		t.Fatalf("rejected operation wrote the current server: %v", err)
	}
}

func TestValidateSmtp2goDNSClaims(t *testing.T) {
	org := fqdnTestOrganization()
	org.Domains[0].DKIMs = []DKIM{{Selector: "gd-tools-1"}}
	for _, tc := range []struct {
		name    string
		records []dns.Smtp2goCNAMEs
		want    []string
	}{
		{"free names", []dns.Smtp2goCNAMEs{{Domain: org.Origin, DKIMName: "smtp._domainkey", ReturnPathName: "bounce"}}, nil},
		{"local DKIM", []dns.Smtp2goCNAMEs{{Domain: org.Origin, DKIMName: " GD-TOOLS-1._domainkey. ", ReturnPathName: "bounce"}},
			[]string{"gd-tools-1._domainkey.example.test", "DKIM entry 1", "SMTP2GO DKIM"}},
		{"mail server", []dns.Smtp2goCNAMEs{{Domain: org.Origin, DKIMName: "smtp._domainkey", ReturnPathName: "hub"}},
			[]string{"hub.example.test", "Server", "SMTP2GO return path"}},
		{"same SMTP2GO name", []dns.Smtp2goCNAMEs{{Domain: org.Origin, DKIMName: "smtp._domainkey", ReturnPathName: "SMTP._DOMAINKEY"}},
			[]string{"smtp._domainkey.example.test", "SMTP2GO DKIM", "SMTP2GO return path"}},
		{"overlapping zones", []dns.Smtp2goCNAMEs{
			{Domain: org.Origin, DKIMName: "one._domainkey", ReturnPathName: "bounce.sub"},
			{Domain: "sub.example.test", DKIMName: "two._domainkey", ReturnPathName: "bounce"},
		}, []string{"bounce.sub.example.test", `"example.test"`, `"sub.example.test"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := org.ValidateSmtp2goDNSClaims(tc.records)
			if tc.want == nil {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				requireFQDNConflict(t, err, tc.want...)
			}
		})
	}
}
