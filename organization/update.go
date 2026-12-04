package organization

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateOrganizationDescribe = `Update an existing organization.

Examples:
  gdt update organization --name "Widgets Ltd."

  gdt update organization \
    --language en \
    --region US`

func UpdateOrganizationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Update selected fields in the organization",
		Long:  updateOrganizationDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateOrganizationRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	organizationCommonFlags(cmd)
	organizationUpdateFlags(cmd)

	return cmd
}

func updateOrganizationRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	var updateErr error
	ui.Reset()
	changed := false

	DisplayName.StringUpdate(cmd, &org.DisplayName, &changed, &updateErr)
	UbuntuPro.StringUpdate(cmd, &org.UbuntuPro, &changed, &updateErr)
	ImprintURL.StringUpdate(cmd, &org.ImprintURL, &changed, &updateErr)
	PrivacyURL.StringUpdate(cmd, &org.PrivacyURL, &changed, &updateErr)
	LogoFile.StringUpdate(cmd, &org.LogoFile, &changed, &updateErr)
	Favicon.StringUpdate(cmd, &org.Favicon, &changed, &updateErr)

	Timezone.StringUpdate(cmd, &org.Timezone, &changed, &updateErr)
	Language.StringUpdate(cmd, &org.Language, &changed, &updateErr)
	Region.StringUpdate(cmd, &org.Region, &changed, &updateErr)

	AdminName.StringUpdate(cmd, &org.AdminName, &changed, &updateErr)
	AdminPswd.StringUpdate(cmd, &org.AdminPswd, &changed, &updateErr)
	RelayName.StringUpdate(cmd, &org.RelayName, &changed, &updateErr)
	RelayPswd.StringUpdate(cmd, &org.RelayPswd, &changed, &updateErr)

	PostSRSdSecret.StringUpdate(cmd, &org.PostSRSdSecret, &changed, &updateErr)
	AppPassword.StringUpdate(cmd, &org.AppPassword, &changed, &updateErr)

	Provider.StringUpdate(cmd, &org.Provider, &changed, &updateErr)
	CloudflareKey.StringUpdate(cmd, &org.CloudflareKey, &changed, &updateErr)
	HetznerKey.StringUpdate(cmd, &org.HetznerKey, &changed, &updateErr)
	IonosKey.StringUpdate(cmd, &org.IonosKey, &changed, &updateErr)

	Smtp2goAPIKey.StringUpdate(cmd, &org.Smtp2goAPIKey, &changed, &updateErr)
	Smtp2goHost.StringUpdate(cmd, &org.Smtp2goHost, &changed, &updateErr)
	Smtp2goUser.StringUpdate(cmd, &org.Smtp2goUser, &changed, &updateErr)
	Smtp2goPswd.StringUpdate(cmd, &org.Smtp2goPswd, &changed, &updateErr)

	SpamhausKey.StringUpdate(cmd, &org.SpamhausKey, &changed, &updateErr)
	SpamratsKey.StringUpdate(cmd, &org.SpamratsKey, &changed, &updateErr)
	AccountOffset.StringUpdate(cmd, &org.AccountOffset, &changed, &updateErr)
	DomainOffset.StringUpdate(cmd, &org.DomainOffset, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("organization %q is not changed", org.DisplayName))
		return nil
	}

	ui.Action(fmt.Sprintf("updating organization %q", org.DisplayName))
	ui.Print(ui.String())

	org.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("organization %q has been updated", org.DisplayName))

	return nil
}
