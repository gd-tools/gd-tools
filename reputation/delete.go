package reputation

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteReputationDescribe = `Delete an existing domain reputation.

A domain reputation defines a spam score offset for inbound mail from the
specified domain.

The offset is defined once for the entire organization.
The change takes effect on the mail server when Rspamd is deployed.`

// DeleteReputationCommand provides the 'delete reputation' command.
func DeleteReputationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reputation <domain>",
		Short: "Delete a spam score offset for an inbound domain",
		Long:  deleteReputationDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteReputationRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteReputations
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteReputationRun deletes an existing reputation from the repository.
func deleteReputationRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	domain := args[0]
	if err := resource.ValidateDomainName(&domain); err != nil {
		return err
	}

	_, pos, err := org.FindReputation(domain)
	if err != nil {
		return err
	}

	org.Reputations = slices.Delete(org.Reputations, pos, pos+1)

	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("reputation %q has been deleted", domain))

	return nil
}
