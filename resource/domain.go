package resource

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

const (
	DefaultDomainAdmin = "Domain Admin"
	DefaultDomainLocal = "admin"

	DefaultDMARC = "v=DMARC1; p=quarantine; pct=100; adkim=s; aspf=s"
)

var (
	DiscoveryHosts = []string{"autoconfig", "autodiscover", "mta-sts"}
)

// Domain is the persistent configuration of an email domain.
type Domain struct {
	// Runtime header.
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`
	Server       *Server        `json:"-"`

	// The persistent content starts right here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	DomName string  `json:"dom_name"`
	V_Short string  `json:"-"`
	Webmail AppDock `json:"webmail"`

	AdminName  string `json:"admin_name"`
	AdminLocal string `json:"admin_local"`
	AdminPswd  string `json:"admin_pswd"`

	// User interface variables.
	DisplayName string `json:"display_name"`
	ImprintURL  string `json:"imprint_url"`
	PrivacyURL  string `json:"privacy_url"`
	LogoFile    string `json:"logo_file"`
	Favicon     string `json:"favicon"`

	// DNS configuration.
	Provider string `json:"provider"`
	Legacy   bool   `json:"legacy"`
	Alias    string `json:"alias"`

	DMARC    string `json:"dmarc"`
	CAA      string `json:"caa"`
	V_DKIM   string `json:"-"`
	DKIMs    []DKIM `json:"dkims"`
	MX       string `json:"mx"`
	Includes string `json:"includes"`

	// SMTP2GO domain configuration.
	Smtp2go bool `json:"smtp2go"`
}

// DiscoverySiteName returns the Caddy filename stem for mail discovery.
func (dom Domain) DiscoverySiteName() string {
	return dom.FQDN() + "-discovery"
}

// SelfcareSiteName returns the Caddy filename stem for the selfcare service.
func (dom Domain) SelfcareSiteName() string {
	return dom.FQDN() + "-selfcare"
}

// WebmailSiteName returns the Caddy filename stem for webmail.
func (dom Domain) WebmailSiteName() string {
	return dom.FQDN() + "-" + dom.WebmailHost()
}

func (dom Domain) DiscoveryPath(paths ...string) string {
	lyt := layout.Prod()

	base := lyt.DataPath(dom.FQDN(), "discovery")
	elems := append([]string{base}, paths...)

	return filepath.Join(elems...)
}

func (dom Domain) WebmailPath(paths ...string) string {
	lyt := layout.Prod()

	base := lyt.DataPath(dom.FQDN(), "webmail")
	elems := append([]string{base}, paths...)

	return filepath.Join(elems...)
}

func (dom Domain) AdminEmail() string {
	return dom.AdminLocal + "@" + dom.DomName
}

func (dom Domain) PostmasterEmail() string {
	return "postmaster@" + dom.DomName
}

func (dom Domain) SelfcarePort() int {
	return dom.Webmail.Port + 1
}

// CertSyncMail renders the marker for postfix/dovecot syncing.
func (dom Domain) CertSyncMail() string {
	return protocol.CertSyncMail
}

// MailHost returns the configured relative name for mail and selfcare.
func (dom Domain) MailHost() string {
	return dom.Organization.MailHost
}

// FQDN returns the public mail and selfcare name for the domain.
func (dom Domain) FQDN() string {
	return protocol.MakeFQDN(dom.MailHost(), dom.DomName)
}

// WebmailHost returns the configured relative name for webmail.
func (dom Domain) WebmailHost() string {
	return dom.Organization.WebmailHost
}

// WebmailFQDN returns the public webmail name for the domain.
func (dom Domain) WebmailFQDN() string {
	return protocol.MakeFQDN(dom.WebmailHost(), dom.DomName)
}

// MailHosts returns the relative names served by the mail server and its certificates.
func (dom Domain) MailHosts() []string {
	hosts := []string{dom.MailHost()}

	if dom.Legacy {
		for _, host := range []string{"imap", "smtp"} {
			if !slices.Contains(hosts, host) {
				hosts = append(hosts, host)
			}
		}
	}

	if alias := NormalizeDNSName(dom.Alias); alias != "" && !slices.Contains(hosts, alias) {
		hosts = append(hosts, alias)
	}

	return hosts
}

// MailFQDNs returns the certificate and SNI names for the domain.
func (dom Domain) MailFQDNs() []string {
	return dom.fqdns(dom.MailHosts())
}

// MailAliasFQDNs returns the additional mail names that need their own Caddy site blocks.
func (dom Domain) MailAliasFQDNs() []string {
	return dom.fqdns(dom.MailHosts()[1:])
}

// AutoFQDN returns the FQDN for the discovery certificate.
func (dom Domain) AutoFQDN() string {
	return protocol.MakeFQDN(DiscoveryHosts[0], dom.DomName)
}

// DiscoveryFQDNs returns the public names served by the discovery site.
func (dom Domain) DiscoveryFQDNs() []string {
	return dom.fqdns(DiscoveryHosts)
}

// AliasHosts returns the relative DNS aliases for discovery and additional mail names.
func (dom Domain) AliasHosts() []string {
	return append(DiscoveryHosts, dom.MailHosts()[1:]...)
}

// AliasFQDNs returns the fully qualified DNS aliases.
func (dom Domain) AliasFQDNs() []string {
	names := dom.AliasHosts()

	for i, host := range names {
		if host == "@" {
			names[i] = dom.DomName
		} else {
			names[i] = protocol.MakeFQDN(host, dom.DomName)
		}
	}

	return names
}

func (dom Domain) fqdns(hosts []string) []string {
	var names []string
	for _, host := range hosts {
		names = append(names, protocol.MakeFQDN(host, dom.DomName))
	}
	return names
}

// GetMXs returns the domain MX records.
func (dom Domain) GetMXs() []dns.RRecord {
	var records []dns.RRecord

	for _, mx := range strings.Split(dom.MX, ",") {
		parts := strings.Split(mx, ":")
		if len(parts) != 2 {
			continue
		}
		prio, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		record := dns.RRecord{
			Prio:  prio,
			Value: parts[1],
		}
		records = append(records, record)
	}

	return records
}

// GetSPF returns the SPF record, i.e. the IPs and Includes.
func (dom Domain) GetSPF() string {
	var values []string

	if dom.Server.IPv4Addr != "" {
		values = append(values, "ip4:"+dom.Server.IPv4Addr)
	}
	if dom.Server.IPv6Addr != "" {
		values = append(values, "ip6:"+dom.Server.IPv6Addr)
	}

	if dom.Includes != "" {
		for _, inc := range strings.Split(dom.Includes, ",") {
			values = append(values, "include:"+inc)
		}
	}

	return fmt.Sprintf("v=spf1 %s -all", strings.Join(values, " "))
}

// LoadAllDomains loads email domains into memory.
func (org *Organization) LoadAllDomains() error {
	if len(org.Domains) == 0 {
		org.Domains = []Domain{} // avoid nil in json file
		return nil
	}

	if org.MailServer == nil {
		return fmt.Errorf("there are email domains, but no mail server")
	}

	org.SortDomains()
	for index := range org.Domains {
		dom := &org.Domains[index]
		dom.Server = org.MailServer
		dom.Layout = org.Layout
		dom.Organization = org

		// TODO collect UsedFQDNs

		org.MailServer.AppDocks = append(org.MailServer.AppDocks, &dom.Webmail)

		if dom.DKIMs == nil {
			dom.DKIMs = []DKIM{}
		}
		if dom.AdminName == "" {
			dom.AdminName = DefaultDomainAdmin
		}
		if dom.AdminLocal == "" {
			dom.AdminLocal = DefaultDomainLocal
		}
	}

	return nil
}

// SortDomains orders servers by domain name.
func (org *Organization) SortDomains() {
	sort.Slice(org.Domains, func(i, j int) bool {
		return org.Domains[i].DomName < org.Domains[j].DomName
	})
}

func (org *Organization) FindDomain(name string) (*Domain, int, error) {
	if org == nil {
		panic("missing Organization in FindDomain()")
	}

	for i := range org.Domains {
		dom := &org.Domains[i]

		if dom.DomName == name {
			return dom, i, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find domain %q", name)
}

// CompleteDomains suggests domain names according to the command:
//   - create: suggest the origin when no domains exist yet
//   - delete: suggest existing domains except the protected origin
//   - otherwise: suggest all existing domains
func (org *Organization) CompleteDomains(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteDomains()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string

	if cmd.Name() == "create" {
		// Guide the user towards creating the origin as the first domain.
		if len(org.Domains) == 0 && strings.HasPrefix(org.Origin, toComplete) {
			names = append(names, org.Origin)
		}

		return names, cobra.ShellCompDirectiveNoFileComp
	}

	for _, dom := range org.Domains {
		// The origin domain cannot be deleted.
		if cmd.Name() == "delete" && dom.DomName == org.Origin {
			continue
		}

		if strings.HasPrefix(dom.DomName, toComplete) {
			names = append(names, dom.DomName)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
