package nextcloud

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateNextcloudDescribe = `Update the configuration of a Nextcloud instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateNextcloudCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Update a Nextcloud instance",
		Long:  updateNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateNextcloudRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Admin.StringAdd(cmd, "")
	Language.StringAdd(cmd, "")
	Region.StringAdd(cmd, "")
	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.RegisterFlagCompletionFunc(Admin.Name, org.CompleteAppUsers)
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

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

	updated := *nxt
	var updateErr error
	changed := false
	ui.Reset()

	Admin.StringUpdate(cmd, &updated.Admin, &changed, &updateErr)
	Language.StringUpdate(cmd, &updated.Language, &changed, &updateErr)
	Region.StringUpdate(cmd, &updated.Region, &changed, &updateErr)
	Provider.StringUpdate(cmd, &updated.Provider, &changed, &updateErr)
	if updateErr != nil {
		return updateErr
	}

	if Admin.StringChanged(cmd) {
		if _, _, err := org.FindUser(updated.Admin); err != nil {
			return err
		}
	}

	if !changed {
		if err := org.SaveCurrentServer(nxt.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("Nextcloud %q is not changed", nxt.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating Nextcloud %q", nxt.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*nxt = updated
	if err := org.SaveOrganizationForServer(nxt.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud %q has been updated", nxt.FQDN()))
	return nil
}
