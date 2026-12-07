package nextcloud

import (
	"fmt"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteNextcloudDescribe = `Remove a Nextcloud instance from the local organization configuration.

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.`

// DeleteNextcloudCommand provides the 'delete nextcloud' command.
func DeleteNextcloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Delete a nextcloud instance",
		Long:  deleteNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteNextcloudRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteNextcloudRun deletes an existing nextcloud from the repository.
func deleteNextcloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	fqdn := args[0]
	_, pos, err := org.FindNextcloud(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no nextcloud %q", fqdn))
		return nil
	}

	server := org.Nextclouds[pos].ServerFQDN
	org.Nextclouds = append(org.Nextclouds[:pos], org.Nextclouds[pos+1:]...)

	if err := org.SaveOrganizationForServer(server); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("nextcloud %q has been deleted", fqdn))

	return nil
}
