package owncloud

import (
	"fmt"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteOwnCloudDescribe = `Remove an ownCloud instance from the organization configuration.

Provide the fully qualified name of the instance.
This command only changes the local configuration.`

// DeleteOwnCloudCommand provides the 'delete owncloud' command.
func DeleteOwnCloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owncloud <fqdn>",
		Short: "Delete an ownCloud instance",
		Long:  deleteOwnCloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteOwnCloudRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteOwnClouds
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteOwnCloudRun deletes an existing owncloud from the repository.
func deleteOwnCloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	fqdn := args[0]
	_, pos, err := org.FindOwnCloud(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no ownCloud %q", fqdn))
		return nil
	}

	server := org.OwnClouds[pos].ServerFQDN
	org.OwnClouds = append(org.OwnClouds[:pos], org.OwnClouds[pos+1:]...)

	if err := org.SaveOrganizationForServer(server); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("ownCloud %q has been deleted", fqdn))

	return nil
}
