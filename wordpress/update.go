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

const updateWordPressDescribe = `Update the configuration of a WordPress instance

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateWordPressCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Update a WordPress instance",
		Long:  updateWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateWordPressRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteWordPresses,
	}

	Language.StringAdd(cmd, "")
	Region.StringAdd(cmd, "")

	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)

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

	var updateErr error
	changed := false
	ui.Reset()

	Language.StringUpdate(cmd, &wpr.Language, &changed, &updateErr)
	Region.StringUpdate(cmd, &wpr.Region, &changed, &updateErr)
	Provider.StringUpdate(cmd, &wpr.Provider, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		if err := org.SaveCurrentServer(wpr.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("WordPress %q is not changed", fqdn))
		return nil
	}

	ui.Action(fmt.Sprintf("updating WordPress %q", fqdn))
	ui.Print(ui.String())

	wpr.UpdatedAt = time.Now().Unix()
	org.CurrentFQDN = wpr.ServerFQDN

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("WordPress %q has been updated", fqdn))

	return nil
}
