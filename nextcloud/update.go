package nextcloud

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateNextcloudDescribe = `Update the local configuration of a Nextcloud instance

Provide the instance FQDN and the flags for the settings to change.
Changes are saved to the local organization configuration only.
Use the deploy command to apply these changes to the target server.`

func UpdateNextcloudCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Update a Nextcloud instance",
		Long:  updateNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateNextcloudRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteNextclouds,
	}

	Salt.StringAdd(cmd, "")

	Language.StringAdd(cmd, "")
	Region.StringAdd(cmd, "")

	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)

	return cmd
}

func updateNextcloudRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, _, err := org.FindNextcloud(fqdn)
	if err != nil {
		return err
	}

	var updateErr error
	changed := false
	ui.Reset()

	Salt.StringUpdate(cmd, &nxt.Salt, &changed, &updateErr)

	Language.StringUpdate(cmd, &nxt.Language, &changed, &updateErr)
	Region.StringUpdate(cmd, &nxt.Region, &changed, &updateErr)

	Provider.StringUpdate(cmd, &nxt.Provider, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("Nextcloud %q is not changed", nxt.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating Nextcloud %q", nxt.FQDN()))
	ui.Print(ui.String())

	nxt.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud %q has been updated", nxt.FQDN()))

	return nil
}
