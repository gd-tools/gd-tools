package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

type WordPress struct {
	// Common part: see resource/organization.go
	AppHeader

	Password string `json:"password"`
	Salt     string `json:"salt"`
}

func (wpr *WordPress) Locale() string {
	return protocol.MakeLocale(wpr.Language, wpr.Region)
}

func (wpr *WordPress) FQDN() string {
	return protocol.MakeFQDN(wpr.HostName, wpr.DomainName)
}

func (wpr *WordPress) IsWWW() bool {
	return wpr.HostName == "www"
}

func (wpr *WordPress) URL() string {
	if wpr.IsWWW() {
		return "https://" + wpr.DomainName
	} else {
		return "https://" + protocol.MakeFQDN(wpr.HostName, wpr.DomainName)
	}
}

func (wpr *WordPress) LinkName() string {
	if wpr.IsWWW() {
		return wpr.DomainName
	} else {
		return wpr.FQDN()
	}
}

func (wpr *WordPress) ComposePath(paths ...string) string {
	lyt := layout.Prod()

	elems := append([]string{wpr.FQDN()}, paths...)

	return lyt.DataPath(elems...)
}

// LoadAllWordPresses loads WordPresses into memory.
func (org *Organization) LoadAllWordPresses() error {
	if org == nil {
		panic("missing Organization in LoadAllWordPresses()")
	}

	if len(org.WordPresses) == 0 {
		org.WordPresses = []WordPress{} // avoid nil in json file
		return nil
	}

	org.SortWordPresses()
	for index := range org.WordPresses {
		wpr := &org.WordPresses[index]
		wpr.Layout = org.Layout
		wpr.Organization = org

		if _, _, err := baseline.FindRelease("wordpress", wpr.Version); err != nil {
			return err
		}

		srv, _, err := org.FindServer(wpr.ServerFQDN)
		if err != nil {
			return fmt.Errorf("WordPress %q: %w", wpr.FQDN(), err)
		}
		wpr.Server = srv

		if err := org.RegisterFQDN(wpr.FQDN()); err != nil {
			return err
		}

		if err := srv.RegisterPort(wpr.DockerPort); err != nil {
			return err
		}
	}

	return nil
}

// SortWordPresses orders WordPresses by FQDN.
func (org *Organization) SortWordPresses() {
	sort.Slice(org.WordPresses, func(i, j int) bool {
		return org.WordPresses[i].FQDN() < org.WordPresses[j].FQDN()
	})
}

// FindWordPress finds a WordPress instance by FQDN.
func (org *Organization) FindWordPress(fqdn string) (*WordPress, int, error) {
	if org == nil {
		panic("missing Organization in FindWordPress()")
	}

	for index := range org.WordPresses {
		wpr := &org.WordPresses[index]
		if wpr.FQDN() == fqdn {
			return wpr, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find WordPress %q", fqdn)
}

// CompleteWordPresses returns all WordPress instances matching a pattern.
func (org *Organization) CompleteWordPresses(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteWordPresses()")
	}

	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, wpr := range org.WordPresses {
		if strings.HasPrefix(wpr.FQDN(), toComplete) {
			names = append(names, wpr.FQDN())
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
