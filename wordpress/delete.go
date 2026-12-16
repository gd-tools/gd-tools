package wordpress

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteWordPressDescribe = `Remove a WordPress instance from the organization

Provide the instance's fully qualified domain name.
An unknown instance is treated as already absent.
Remove deployed files and DNS records manually where applicable.`

// DeleteWordPressCommand provides the 'delete wordpress' command.
func DeleteWordPressCommand(_ *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Delete a WordPress instance",
		Long:  deleteWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteWordPressRun(cmd, args[0])
		},
		ValidArgsFunction: org.CompleteWordPresses,
	}

	return cmd
}

// deleteWordPressRun deletes an existing wordpress from the repository.
func deleteWordPressRun(cmd *cobra.Command, fqdn string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	wpr, pos, err := org.FindWordPress(fqdn)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no WordPress %q", fqdn))
		return nil
	}

	org.CurrentFQDN = wpr.ServerFQDN
	org.WordPresses = slices.Delete(org.WordPresses, pos, pos+1)

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	msg := fmt.Sprintf("WordPress %q has been deleted from %s", fqdn, org.CurrentFQDN)
	ui.Verified(msg)

	return nil
}
