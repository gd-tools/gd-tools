package domain

import (
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showDomainDescribe = `Show email domains in the current organization.

Without an argument, list all configured domains and their account addresses.
Provide a domain name to show its mail settings and account addresses.`

func ShowDomainCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domain [name]",
		Short: "Show configured email domains",
		Long:  showDomainDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return showDomainRun(args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteDomains
	}
	return cmd
}

func showDomainRun(args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		accounts := make(map[string][]string)
		for _, acct := range org.Accounts {
			name := acct.DomainName()
			accounts[name] = append(accounts[name], acct.Email)
		}
		names := make([]string, 0, len(org.Domains))
		for _, dom := range org.Domains {
			names = append(names, dom.DomName)
		}
		slices.Sort(names)
		for index, name := range names {
			if index > 0 {
				ui.Println("")
			}
			ui.Printf("Domain: %s\n", name)
			emails := accounts[name]
			slices.Sort(emails)
			for _, email := range emails {
				ui.Printf("  %s\n", email)
			}
		}
		return nil
	}

	name := args[0]
	if err := resource.ValidateDomainName(&name); err != nil {
		return err
	}
	dom, _, err := org.FindDomain(name)
	if err != nil {
		return err
	}
	if org.MailServer != nil {
		if err := org.SaveCurrentServer(org.MailFQDN()); err != nil {
			return err
		}
	}
	ui.Printf("Domain:       %s\n", dom.DomName)
	ui.Printf("Mail server:  %s\n", org.MailFQDN())
	ui.Printf("DNS provider: %s\n", ui.Dash(dom.Provider))
	ui.Printf("MX:           %s\n", ui.Dash(dom.MX))
	if dom.Server != nil {
		ui.Printf("SPF:          %s\n", dom.GetSPF())
	}
	ui.Printf("DMARC:        %s\n", ui.Dash(dom.DMARC))
	ui.Printf("CAA:          %s\n", ui.Dash(dom.CAA))
	ui.Printf("Favicon:      %s\n", ui.Dash(dom.Favicon))
	for _, key := range dom.DKIMs {
		ui.Printf("DKIM:         %s\n", key.Selector)
	}
	for _, acct := range org.Accounts {
		if acct.DomainName() == dom.DomName {
			ui.Printf("Account:      %s\n", acct.Email)
		}
	}
	return nil
}
