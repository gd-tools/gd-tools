package resource

import (
	"fmt"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type appSite struct {
	fqdn   string
	apex   string
	server string
	owner  string
}

func (org *Organization) appSites() []appSite {
	var sites []appSite
	add := func(kind, fqdn, apex, server string) {
		sites = append(sites, appSite{fqdn: fqdn, apex: apex, server: server,
			owner: fmt.Sprintf("%s %q", kind, fqdn)})
	}
	for _, app := range org.Nextclouds {
		add("Nextcloud", app.FQDN(), "", app.ServerFQDN)
	}
	for _, app := range org.Seafiles {
		add("Seafile", app.FQDN(), "", app.ServerFQDN)
	}
	for _, app := range org.OwnClouds {
		add("ownCloud", app.FQDN(), "", app.ServerFQDN)
	}
	for _, app := range org.WordPresses {
		var apex string
		if app.IsWWW() {
			apex = app.LinkName()
		}
		add("WordPress", app.FQDN(), apex, app.ServerFQDN)
	}
	for _, redirect := range org.Redirects {
		var apex string
		if redirect.IsWWW() {
			apex = redirect.LinkName()
		}
		add("Redirect", redirect.FQDN(), apex, redirect.ServerFQDN)
	}
	return sites
}

// ValidateFQDNs checks public names, DNS records and Caddy files for collisions.
func (org *Organization) ValidateFQDNs() error {
	if err := org.ValidateServiceFQDNs(); err != nil {
		return err
	}
	if err := org.ValidateDNSClaims(); err != nil {
		return err
	}
	return org.ValidateCaddySitePaths()
}

// ValidateServiceFQDNs rejects competing public identities across the organization.
func (org *Organization) ValidateServiceFQDNs() error {
	owners := make(map[string]string)
	claim := func(name, owner string) error {
		name = NormalizeDNSName(name)
		if name == "" {
			return nil
		}
		if previous, ok := owners[name]; ok {
			return fmt.Errorf("FQDN %q is claimed by %s and %s", name, previous, owner)
		}
		owners[name] = owner
		return nil
	}

	mail := NormalizeDNSName(org.MailFQDN())
	for _, srv := range org.Servers {
		if err := claim(srv.FQDN(), fmt.Sprintf("Server %q", srv.FQDN())); err != nil {
			return err
		}
	}
	if org.MailHost != "" && org.Origin != "" && owners[mail] == "" {
		owners[mail] = "the organization mail server"
	}

	for _, dom := range org.Domains {
		dom.Organization = org
		owner := fmt.Sprintf("Domain %q", dom.DomName)
		// Primary selfcare shares the organization's mail server identity.
		if NormalizeDNSName(dom.DomName) != NormalizeDNSName(org.Origin) {
			if err := claim(dom.FQDN(), "mail and selfcare for "+owner); err != nil {
				return err
			}
		}
		for _, name := range dom.MailAliasFQDNs() {
			if err := claim(name, "mail alias for "+owner); err != nil {
				return err
			}
		}
		for _, name := range dom.DiscoveryFQDNs() {
			if err := claim(name, "discovery for "+owner); err != nil {
				return err
			}
		}
		if err := claim(dom.WebmailFQDN(), "webmail for "+owner); err != nil {
			return err
		}
	}

	for _, site := range org.appSites() {
		if err := claim(site.fqdn, site.owner); err != nil {
			return err
		}
		if err := claim(site.apex, site.owner); err != nil {
			return err
		}
	}
	return nil
}

type dnsClaim struct {
	name  string
	kind  dns.RRSetType
	owner string
}

// ValidateDNSClaims checks the record sets generated from local configuration.
func (org *Organization) ValidateDNSClaims() error {
	return org.validateDNSClaims()
}

// ValidateSmtp2goDNSClaims checks provider-supplied names alongside local DNS claims.
func (org *Organization) ValidateSmtp2goDNSClaims(records []dns.Smtp2goCNAMEs) error {
	var claims []dnsClaim
	for _, record := range records {
		dkim, returnPath := record.FQDNs()
		claims = append(claims,
			dnsClaim{name: dkim, kind: dns.RR_CNAME, owner: fmt.Sprintf("SMTP2GO DKIM for Domain %q", record.Domain)},
			dnsClaim{name: returnPath, kind: dns.RR_CNAME, owner: fmt.Sprintf("SMTP2GO return path for Domain %q", record.Domain)},
		)
	}
	return org.validateDNSClaims(claims...)
}

func (org *Organization) validateDNSClaims(additional ...dnsClaim) error {
	owners := make(map[string][]dnsClaim)
	claim := func(name string, kind dns.RRSetType, owner string) error {
		name = NormalizeDNSName(name)
		if name == "" {
			return nil
		}
		for _, previous := range owners[name] {
			if kind == previous.kind || kind == dns.RR_CNAME || previous.kind == dns.RR_CNAME {
				return fmt.Errorf("DNS name %q is claimed by %s (%s) and %s (%s)", name, previous.owner, previous.kind, owner, kind)
			}
		}
		owners[name] = append(owners[name], dnsClaim{kind: kind, owner: owner})
		return nil
	}

	for _, srv := range org.Servers {
		owner := fmt.Sprintf("Server %q", srv.FQDN())
		for _, kind := range []dns.RRSetType{dns.RR_A, dns.RR_AAAA} {
			if err := claim(srv.FQDN(), kind, owner); err != nil {
				return err
			}
		}
	}
	for _, dom := range org.Domains {
		dom.Organization = org
		owner := fmt.Sprintf("Domain %q", dom.DomName)
		if NormalizeDNSName(dom.DomName) == NormalizeDNSName(org.Origin) {
			// Its A/AAAA records are the primary mail server's records.
			if err := claim(dom.FQDN(), dns.RR_TXT, "mail host SPF for "+owner); err != nil {
				return err
			}
		} else if err := claim(dom.FQDN(), dns.RR_CNAME, "mail and selfcare for "+owner); err != nil {
			return err
		}
		aliases := make(map[string]bool)
		for _, fqdn := range dom.AliasFQDNs() {
			name := NormalizeDNSName(fqdn)
			if !aliases[name] {
				if err := claim(name, dns.RR_CNAME, "DNS alias for "+owner); err != nil {
					return err
				}
				aliases[name] = true
			}
		}
		if err := claim(dom.WebmailFQDN(), dns.RR_CNAME, "webmail for "+owner); err != nil {
			return err
		}

		for _, kind := range []dns.RRSetType{dns.RR_MX, dns.RR_TXT} {
			if err := claim(dom.DomName, kind, owner); err != nil {
				return err
			}
		}
		if dom.CAA != "" {
			if err := claim(dom.DomName, dns.RR_CAA, owner); err != nil {
				return err
			}
		}
		for _, host := range []string{"_dmarc", "_mta-sts", "_smtp._tls"} {
			if err := claim(protocol.MakeFQDN(host, dom.DomName), dns.RR_TXT, host+" for "+owner); err != nil {
				return err
			}
		}
		for i, entry := range dom.DKIMs {
			kind := dns.RR_TXT
			if entry.CNAME != "" {
				kind = dns.RR_CNAME
			}
			name := protocol.MakeFQDN(entry.Selector+"._domainkey", dom.DomName)
			if err := claim(name, kind, fmt.Sprintf("DKIM entry %d of %s", i+1, owner)); err != nil {
				return err
			}
		}
	}

	for _, site := range org.appSites() {
		if err := claim(site.fqdn, dns.RR_CNAME, site.owner); err != nil {
			return err
		}
		if site.apex != "" {
			for _, kind := range []dns.RRSetType{dns.RR_A, dns.RR_AAAA} {
				if err := claim(site.apex, kind, site.owner); err != nil {
					return err
				}
			}
		}
	}
	for _, record := range additional {
		if err := claim(record.name, record.kind, record.owner); err != nil {
			return err
		}
	}
	return nil
}

// ValidateCaddySitePaths checks the generated filenames on each hosting server.
func (org *Organization) ValidateCaddySitePaths() error {
	type sitePath struct {
		server string
		path   string
	}
	owners := make(map[sitePath]string)
	claim := func(server, stem, owner string) error {
		path := layout.Layout{}.CaddySitePath(stem)
		key := sitePath{server: NormalizeDNSName(server), path: path}
		if previous, ok := owners[key]; ok {
			return fmt.Errorf("Caddy site file %q on %q is claimed by %s and %s", path, key.server, previous, owner)
		}
		owners[key] = owner
		return nil
	}
	mail := org.MailFQDN()
	for _, srv := range org.Servers {
		if NormalizeDNSName(srv.FQDN()) != NormalizeDNSName(mail) {
			if err := claim(srv.FQDN(), srv.FQDN(), fmt.Sprintf("apps overview of Server %q", srv.FQDN())); err != nil {
				return err
			}
		}
	}
	for _, dom := range org.Domains {
		dom.Organization = org
		for _, site := range []struct{ kind, stem string }{
			{"discovery", dom.DiscoverySiteName()},
			{"selfcare", dom.SelfcareSiteName()},
			{"webmail", dom.WebmailSiteName()},
		} {
			if err := claim(mail, site.stem, fmt.Sprintf("%s for Domain %q", site.kind, dom.DomName)); err != nil {
				return err
			}
		}
	}
	for _, site := range org.appSites() {
		if err := claim(site.server, site.fqdn, site.owner); err != nil {
			return err
		}
	}
	return nil
}
