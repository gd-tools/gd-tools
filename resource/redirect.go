package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

type Redirect struct {
	// Common part: see resource/organization.go
	AppHeader

	Target string `json:"target"`
	Temp   bool   `json:"temp"`
}

func (rdr Redirect) FQDN() string {
	return protocol.MakeFQDN(rdr.HostName, rdr.DomainName)
}

func (rdr Redirect) IsWWW() bool {
	return rdr.HostName == "www"
}

// PublicFQDN returns the host that serves the redirect to the target.
func (rdr Redirect) PublicFQDN() string {
	if rdr.IsWWW() {
		return rdr.DomainName
	}
	return rdr.FQDN()
}

// LoadAllRedirects resolves hosting servers and runtime references.
func (org *Organization) LoadAllRedirects() error {
	if len(org.Redirects) == 0 {
		org.Redirects = []Redirect{} // avoid nil in json file
		return nil
	}

	org.SortRedirects()
	for index := range org.Redirects {
		rdr := &org.Redirects[index]
		rdr.Layout = org.Layout
		rdr.Organization = org

		srv, _, err := org.FindServer(rdr.ServerFQDN)
		if err != nil {
			return fmt.Errorf("redirect %q: %w", rdr.FQDN(), err)
		}
		rdr.Server = srv
	}

	return nil
}

// SortRedirects orders redirects by FQDN.
func (org *Organization) SortRedirects() {
	sort.Slice(org.Redirects, func(i, j int) bool {
		return org.Redirects[i].FQDN() < org.Redirects[j].FQDN()
	})
}

func (org *Organization) FindRedirect(fqdn string) (*Redirect, int, error) {
	if org == nil {
		panic("missing Organization in FindRedirect()")
	}

	for index := range org.Redirects {
		rdr := &org.Redirects[index]

		if rdr.FQDN() == fqdn {
			return rdr, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find redirect %q", fqdn)
}

// CompleteRedirects returns redirect FQDNs matching the given prefix.
func (org *Organization) CompleteRedirects(_ *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteRedirects()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, rdr := range org.Redirects {
		if fqdn := rdr.FQDN(); strings.HasPrefix(fqdn, prefix) {
			names = append(names, fqdn)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
