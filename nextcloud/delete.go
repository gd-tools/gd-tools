package nextcloud

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteNextcloudDescribe = `Remove a Nextcloud instance from the organization

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.
Remove deployed files and DNS records manually where applicable.`

// DeleteNextcloudCommand provides the 'delete nextcloud' command.
func DeleteNextcloudCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Delete a nextcloud instance",
		Long:  deleteNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteNextcloudRun(args[0])
		},
		ValidArgsFunction: org.CompleteNextclouds,
	}

	return cmd
}

// deleteNextcloudRun deletes an existing nextcloud from the repository.
func deleteNextcloudRun(fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, pos, err := org.FindNextcloud(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no Nextcloud %q", fqdn))
		return nil
	}

	server := nxt.ServerFQDN
	org.Nextclouds = slices.Delete(org.Nextclouds, pos, pos+1)

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	msg := fmt.Sprintf("Nextcloud %q has been deleted from %s", fqdn, server)
	ui.Verified(msg)

	return nil
}
