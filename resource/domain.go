package resource

import (
	"fmt"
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

// TODO remove after update
type Webmail struct {
	Port int `json:"port"`
}

// Domain is the persistent configuration of an email domain.
type Domain struct {
	// Common part: see resource/organization.go
	AppHeader

	// TODO remove after update
	DomName string  `json:"dom_name"`
	Webmail Webmail `json:"webmail"`

	// Domain admin
	AdminName  string `json:"admin_name"`
	AdminLocal string `json:"admin_local"`
	AdminPswd  string `json:"admin_pswd"`

	// User interface variables
	DisplayName string `json:"display_name"`
	ImprintURL  string `json:"imprint_url"`
	PrivacyURL  string `json:"privacy_url"`
	LogoFile    string `json:"logo_file"`
	Favicon     string `json:"favicon"`

	// DNS configuration
	Legacy bool   `json:"legacy"`
	Alias  string `json:"alias"`

	Selector string `json:"-"`
	DKIMs    []DKIM `json:"dkims"`

	DMARC    string `json:"dmarc"`
	CAA      string `json:"caa"`
	MX       string `json:"mx"`
	Includes string `json:"includes"`

	// SMTP2GO domain configuration
	Smtp2go bool `json:"smtp2go"`
}

func (dom Domain) AdminEmail() string {
	return dom.AdminLocal + "@" + dom.DomainName
}

func (dom Domain) PostmasterEmail() string {
	return "postmaster@" + dom.DomainName
}

func (dom Domain) SelfcareUID() string {
	return dom.Server.SelfcareUser.UID
}

func (dom Domain) SelfcareGID() string {
	return dom.Server.SelfcareUser.GID
}

func (dom Domain) WebmailPort() int {
	return dom.DockerPort
}

func (dom Domain) SelfcarePort() int {
	return dom.DockerPort + 1
}

// WebmailHost returns the configured relative name for webmail.
func (dom Domain) WebmailHost() string {
	return dom.Organization.WebmailHost
}

// WebmailFQDN returns the public webmail name for the domain.
func (dom Domain) WebmailFQDN() string {
	return protocol.MakeFQDN(dom.WebmailHost(), dom.DomainName)
}

// SelfcareHost returns the configured relative name for mail and selfcare.
func (dom Domain) SelfcareHost() string {
	return dom.Organization.MailHost
}

// SelfcareFQDN returns the public mail and selfcare name for the domain.
func (dom Domain) SelfcareFQDN() string {
	return protocol.MakeFQDN(dom.SelfcareHost(), dom.DomainName)
}

// MailHosts returns the relative names served by the mail server and its certificates.
func (dom Domain) MailHosts() []string {
	hosts := []string{dom.SelfcareHost()}

	if dom.Legacy {
		for _, host := range []string{"imap", "smtp"} {
			if !slices.Contains(hosts, host) {
				hosts = append(hosts, host)
			}
		}
	}

	if dom.Alias != "" && !slices.Contains(hosts, dom.Alias) {
		hosts = append(hosts, dom.Alias)
	}

	return hosts
}

// MailFQDNs returns the certificate and SNI names for the domain.
func (dom Domain) MailFQDNs() []string {
	return dom.fqdns(dom.MailHosts())
}

// DiscoveryHosts returns the relative names served by the discovery site.
func (dom Domain) DiscoveryHosts() []string {
	return []string{"autoconfig", "autodiscover", "mta-sts"}
}

// DiscoveryFQDNs returns the public names served by the discovery site.
func (dom Domain) DiscoveryFQDNs() []string {
	return dom.fqdns(dom.DiscoveryHosts())
}

// DiscoverySite returns the filename for the discovery site.
func (dom Domain) DiscoverySite() string {
	return protocol.MakeFQDN(dom.DiscoveryHosts()[0], dom.DomainName)
}

// Internal function to turn a list of hosts into FQDNs.
func (dom Domain) fqdns(hosts []string) []string {
	var names []string

	for _, host := range hosts {
		names = append(names, protocol.MakeFQDN(host, dom.DomainName))
	}

	return names
}

// DiscoveryPath is the root for the "autoconfig & friends" files.
func (dom Domain) DiscoveryPath(paths ...string) string {
	lyt := layout.Prod()

	elems := append([]string{dom.DiscoverySite()}, paths...)

	return lyt.DataPath(elems...)
}

func (dom Domain) SelfcarePath(paths ...string) string {
	lyt := layout.Prod()

	elems := append([]string{dom.SelfcareFQDN()}, paths...)

	return lyt.DataPath(elems...)
}

func (dom Domain) WebmailPath(paths ...string) string {
	lyt := layout.Prod()

	elems := append([]string{dom.WebmailFQDN()}, paths...)

	return lyt.DataPath(elems...)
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

		// TODO remove after update
		if dom.DomName != "" {
			dom.DomainName = dom.DomName
		}
		if dom.Webmail.Port != 0 {
			dom.DockerPort = dom.Webmail.Port
		}
		if dom.Language == "" {
			dom.Language = org.Language
		}
		if dom.Region == "" {
			dom.Region = org.Region
		}

		if dom.HostName == "" {
			dom.HostName = org.MailHost
		}
		if dom.ServerFQDN == "" {
			dom.ServerFQDN = org.MailServer.FQDN()
		}

		if dom.DKIMs == nil {
			dom.DKIMs = []DKIM{}
		}
		if dom.AdminName == "" {
			dom.AdminName = DefaultDomainAdmin
		}
		if dom.AdminLocal == "" {
			dom.AdminLocal = DefaultDomainLocal
		}

		if dom.DockerPort == 0 {
			port, err := dom.Server.FindUnusedPort()
			if err != nil {
				return err
			}
			dom.DockerPort = port
		}
	}

	return nil
}

// SortDomains orders domains by domain name.
func (org *Organization) SortDomains() {
	sort.Slice(org.Domains, func(i, j int) bool {
		return org.Domains[i].DomainName < org.Domains[j].DomainName
	})
}

func (org *Organization) FindDomain(name string) (*Domain, int, error) {
	if org == nil {
		panic("missing Organization in FindDomain()")
	}

	for i := range org.Domains {
		dom := &org.Domains[i]

		if dom.DomainName == name {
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
		if cmd.Name() == "delete" && dom.DomainName == org.Origin {
			continue
		}

		if strings.HasPrefix(dom.DomainName, toComplete) {
			names = append(names, dom.DomainName)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
