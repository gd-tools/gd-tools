package domain

import (
	"fmt"
	"slices"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateDomainDescribe = `Update the saved configuration of an email domain.

Provide the domain name and the configuration flags to change.`

func UpdateDomainCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domain <name>",
		Short: "Update an email domain",
		Long:  updateDomainDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateDomainRun(lyt, cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, err := resource.GetOrganization(true)
	if err != nil {
		org = &resource.Organization{}
	} else {
		cmd.ValidArgsFunction = org.CompleteDomains
	}

	DisplayName.StringAdd(cmd, "")
	ImprintURL.StringAdd(cmd, org.ImprintURL)
	PrivacyURL.StringAdd(cmd, org.PrivacyURL)
	LogoFile.StringAdd(cmd, org.LogoFile)
	Favicon.StringAdd(cmd, "")
	AdminPswd.StringAdd(cmd, "")
	DMARC.StringAdd(cmd, resource.DefaultDMARC)
	CAA.StringAdd(cmd, resource.DefaultCAA)
	MX.StringAdd(cmd, "10:"+org.MailFQDN())
	SPF.StringAdd(cmd, "")
	Smtp2go.BoolAdd(cmd, false)
	Legacy.BoolAdd(cmd, false)
	Alias.StringAdd(cmd, "")

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func updateDomainRun(_ *layout.Layout, cmd *cobra.Command, name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if err := resource.ValidateDomainName(&name); err != nil {
		return err
	}
	dom, index, err := org.FindDomain(name)
	if err != nil {
		return err
	}

	updated := *dom
	var updateErr error
	ui.Reset()
	changed := false

	DisplayName.StringUpdate(cmd, &updated.DisplayName, &changed, &updateErr)
	ImprintURL.StringUpdate(cmd, &updated.ImprintURL, &changed, &updateErr)
	PrivacyURL.StringUpdate(cmd, &updated.PrivacyURL, &changed, &updateErr)
	LogoFile.StringUpdate(cmd, &updated.LogoFile, &changed, &updateErr)
	Favicon.StringUpdate(cmd, &updated.Favicon, &changed, &updateErr)
	AdminPswd.StringUpdate(cmd, &updated.AdminPswd, &changed, &updateErr)
	DMARC.StringUpdate(cmd, &updated.DMARC, &changed, &updateErr)
	// TODO add more flags
	Smtp2go.BoolUpdate(cmd, &updated.Smtp2go, &changed)
	Legacy.BoolUpdate(cmd, &updated.Legacy, &changed)
	Alias.StringUpdate(cmd, &updated.Alias, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if org.MailServer != nil {
			if err := org.SaveCurrentServer(org.MailFQDN()); err != nil {
				return err
			}
		}
		ui.Verified(fmt.Sprintf("domain %q is not changed", dom.DomName))
		return nil
	}

	candidate := *org
	candidate.Domains = slices.Clone(org.Domains)
	candidate.Domains[index] = updated
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Action(fmt.Sprintf("updating domain %q", dom.DomName))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*dom = updated
	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("domain %q has been updated", dom.DomName))

	return nil
}
