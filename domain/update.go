package domain

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateDomainDescribe = `Update the saved configuration of an email domain.

Provide the domain name and the configuration flags to change.`

func UpdateDomainCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(true)
	if org == nil {
		org = resource.GetEmptyOrganization()
	}

	cmd := &cobra.Command{
		Use:   "domain <name>",
		Short: "Update an email domain",
		Long:  updateDomainDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateDomainRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteDomains,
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

func updateDomainRun(cmd *cobra.Command, name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	dom, _, err := org.FindDomain(name)
	if err != nil {
		return err
	}

	var updateErr error
	ui.Reset()
	changed := false

	DisplayName.StringUpdate(cmd, &dom.DisplayName, &changed, &updateErr)
	ImprintURL.StringUpdate(cmd, &dom.ImprintURL, &changed, &updateErr)
	PrivacyURL.StringUpdate(cmd, &dom.PrivacyURL, &changed, &updateErr)
	LogoFile.StringUpdate(cmd, &dom.LogoFile, &changed, &updateErr)
	Favicon.StringUpdate(cmd, &dom.Favicon, &changed, &updateErr)
	AdminPswd.StringUpdate(cmd, &dom.AdminPswd, &changed, &updateErr)
	DMARC.StringUpdate(cmd, &dom.DMARC, &changed, &updateErr)
	// TODO add more flags
	Smtp2go.BoolUpdate(cmd, &dom.Smtp2go, &changed)
	Legacy.BoolUpdate(cmd, &dom.Legacy, &changed)
	Alias.StringUpdate(cmd, &dom.Alias, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if err := org.SaveCurrentServer(org.MailFQDN()); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("domain %q is not changed", dom.DomName))
		return nil
	}

	ui.Action(fmt.Sprintf("updating domain %q", dom.DomName))
	ui.Print(ui.String())

	dom.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("domain %q has been updated", dom.DomName))

	return nil
}
