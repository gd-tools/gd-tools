package wordpress

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateWordPressDescribe = `Update the configuration of a WordPress instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateWordPressCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Update a WordPress instance",
		Long:  updateWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateWordPressRun(cmd, args[0])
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
		cmd.ValidArgsFunction = org.CompleteWordPresses
	}

	return cmd
}

func updateWordPressRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	wpr, _, err := org.FindWordPress(fqdn)
	if err != nil {
		return err
	}

	updated := *wpr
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
		if err := org.SaveCurrentServer(wpr.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("WordPress %q is not changed", wpr.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating WordPress %q", wpr.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*wpr = updated
	if err := org.SaveOrganizationForServer(wpr.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("WordPress %q has been updated", wpr.FQDN()))
	return nil
}
