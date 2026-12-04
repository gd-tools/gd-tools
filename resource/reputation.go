package resource

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/cobra"
)

// Reputation marks a domain to which the organization's DomainOffset applies.
type Reputation struct {
	// Runtime header.
	Layout       *layout.Layout `json:"-"`
	Organization *Organization  `json:"-"`
	Server       *Server        `json:"-"`

	// The persistent content starts right here.
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`

	Domain string `json:"domain"`
}

// LoadAllReputations attaches reputation entries to the organization's mail server.
func (org *Organization) LoadAllReputations() error {
	if len(org.Reputations) == 0 {
		return nil
	}
	if org.MailServer == nil {
		return fmt.Errorf("no mail server - check 'gdt create server'")
	}

	for index := range org.Reputations {
		rep := &org.Reputations[index]
		if err := ValidateDomainName(&rep.Domain); err != nil {
			return fmt.Errorf("invalid reputation domain: %w", err)
		}
	}
	org.SortReputations()
	for index := range org.Reputations {
		rep := &org.Reputations[index]
		if index > 0 && rep.Domain == org.Reputations[index-1].Domain {
			return fmt.Errorf("duplicate reputation %q in organization configuration", rep.Domain)
		}
		rep.Server = org.MailServer
		rep.Layout = org.Layout
		rep.Organization = org
	}
	return nil
}

// SortReputations orders reputation entries by domain.
func (org *Organization) SortReputations() {
	sort.Slice(org.Reputations, func(i, j int) bool {
		return org.Reputations[i].Domain < org.Reputations[j].Domain
	})
}

// FindReputation returns the reputation entry for domain.
func (org *Organization) FindReputation(domain string) (*Reputation, int, error) {
	if org == nil {
		panic("missing Organization in FindReputation()")
	}

	for index := range org.Reputations {
		rep := &org.Reputations[index]
		if domain == rep.Domain {
			return rep, index, nil
		}
	}

	return nil, -1, fmt.Errorf("could not find reputation %q", domain)
}

func (org *Organization) CompleteReputations(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if org == nil {
		panic("missing Organization in CompleteReputations()")
	}

	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, rep := range org.Reputations {
		if strings.HasPrefix(rep.Domain, toComplete) {
			names = append(names, rep.Domain)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}
