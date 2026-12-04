package owncloud

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateOwnCloudDescribe = `Update the configuration of an ownCloud instance.

Provide the instance FQDN and the flags to update.
The command saves the changes in the organization configuration.`

func UpdateOwnCloudCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owncloud <fqdn>",
		Short: "Update an ownCloud instance",
		Long:  updateOwnCloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateOwnCloudRun(cmd, args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	Admin.StringAdd(cmd, "")
	Provider.StringAdd(cmd, "")
	dns.AddProviderOptions(cmd)
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.RegisterFlagCompletionFunc(Admin.Name, org.CompleteAppUsers)
		cmd.ValidArgsFunction = org.CompleteOwnClouds
	}

	return cmd
}

func updateOwnCloudRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	ocl, _, err := org.FindOwnCloud(fqdn)
	if err != nil {
		return err
	}

	updated := *ocl
	var updateErr error
	changed := false
	ui.Reset()

	Admin.StringUpdate(cmd, &updated.Admin, &changed, &updateErr)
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
		if err := org.SaveCurrentServer(ocl.ServerFQDN); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("ownCloud %q is not changed", ocl.FQDN()))
		return nil
	}

	ui.Action(fmt.Sprintf("updating ownCloud %q", ocl.FQDN()))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*ocl = updated
	if err := org.SaveOrganizationForServer(ocl.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("ownCloud %q has been updated", ocl.FQDN()))
	return nil
}
