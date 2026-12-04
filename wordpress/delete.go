package wordpress

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteWordPressDescribe = `Remove a WordPress instance from the local organization configuration.

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.
Remove deployed files and DNS records manually where applicable.`

// DeleteWordPressCommand provides the 'delete wordpress' command.
func DeleteWordPressCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Delete a WordPress instance",
		Long:  deleteWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteWordPressRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteWordPresses
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteWordPressRun deletes an existing wordpress from the repository.
func deleteWordPressRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	fqdn := args[0]
	if err := resource.ValidateDomainName(&fqdn); err != nil {
		return err
	}
	_, pos, err := org.FindWordPress(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no wordpress %q", fqdn))
		return nil
	}

	server := org.WordPresses[pos].ServerFQDN
	org.WordPresses = slices.Delete(org.WordPresses, pos, pos+1)

	if err := org.SaveOrganizationForServer(server); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("wordpress %q has been deleted", fqdn))

	return nil
}
