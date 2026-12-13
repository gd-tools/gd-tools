package organization

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func ShowRestrictedDomainCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "restricted-domain",
		Short:             "List domains excluded from domain-wide sender allowlisting",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(_ *cobra.Command, _ []string) error {
			org, err := resource.GetOrganization(true)
			if err != nil {
				return err
			}
			if len(org.RestrictedDomains) == 0 {
				ui.Println("there are no restricted domains")
			}
			for _, domain := range org.RestrictedDomains {
				ui.Println(domain)
			}
			return nil
		},
	}
}

func CreateRestrictedDomainCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "restricted-domain <domain>",
		Short:             "Exclude a domain and its subdomains from domain-wide sender allowlisting",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(_ *cobra.Command, args []string) error {
			org, err := resource.GetOrganization(true)
			if err != nil {
				return err
			}
			name := args[0]
			if err := resource.ValidateSenderDomain(&name); err != nil {
				return err
			}
			if slices.Contains(org.RestrictedDomains, name) {
				return fmt.Errorf("restricted domain %q already exists", name)
			}
			org.RestrictedDomains = append(org.RestrictedDomains, name)
			if err := org.SaveOrganization(); err != nil {
				return err
			}
			ui.Verified(fmt.Sprintf("restricted domain %q has been created", name))
			return nil
		},
	}
}

func DeleteRestrictedDomainCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "restricted-domain <domain>",
		Short: "Remove a sender domain restriction",
		Args:  cobra.ExactArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
			var matches []string
			if org := resource.GetCurrentOrganization(); org != nil && len(args) == 0 {
				for _, name := range org.RestrictedDomains {
					if strings.HasPrefix(name, strings.ToLower(prefix)) {
						matches = append(matches, name)
					}
				}
			}
			return matches, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(_ *cobra.Command, args []string) error {
			org, err := resource.GetOrganization(true)
			if err != nil {
				return err
			}
			name := args[0]
			if err := resource.ValidateSenderDomain(&name); err != nil {
				return err
			}
			pos := slices.Index(org.RestrictedDomains, name)
			if pos < 0 {
				ui.Verified(fmt.Sprintf("there is no restricted domain %q", name))
				return nil
			}
			org.RestrictedDomains = slices.Delete(org.RestrictedDomains, pos, pos+1)
			if err := org.SaveOrganization(); err != nil {
				return err
			}
			ui.Verified(fmt.Sprintf("restricted domain %q has been deleted", name))
			return nil
		},
	}
}
