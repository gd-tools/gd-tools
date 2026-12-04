package domain

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteDomainDescribe = `Remove an email domain from the local organization configuration.

An unknown domain is treated as already absent.
The primary domain and domains with email accounts are protected.
Clean up any deployed resources separately.`

func DeleteDomainCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domain <domain>",
		Short: "Delete a email domain",
		Long:  deleteDomainDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteDomainRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteDomains
	}
	return cmd
}

func deleteDomainRun(name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&name); err != nil {
		return err
	}
	_, pos, err := org.FindDomain(name)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no domain %q", name))
		return nil
	}

	if name == org.Origin {
		return fmt.Errorf("cannot delete primary domain %q", name)
	}
	for _, account := range org.Accounts {
		if account.DomainName() == name {
			return fmt.Errorf("cannot delete domain %q: account %q still belongs to it", name, account.Email)
		}
	}

	org.Domains = slices.Delete(org.Domains, pos, pos+1)
	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("domain %q has been deleted", name))
	return nil
}
