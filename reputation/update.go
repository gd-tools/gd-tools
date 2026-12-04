package reputation

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateReputationDescribe = `Change the domain of an existing reputation entry.

The new domain uses the organization's spam score offset.
The change takes effect on the mail server when Rspamd is deployed.`

func UpdateReputationCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reputation <domain> <new-domain>",
		Short: "Change the domain of a reputation entry",
		Long:  updateReputationDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			return updateReputationRun(args[0], args[1])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteReputations
	}
	return cmd
}

func updateReputationRun(domain, newDomain string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&domain); err != nil {
		return err
	}
	if err := resource.ValidateDomainName(&newDomain); err != nil {
		return err
	}

	rep, _, err := org.FindReputation(domain)
	if err != nil {
		return err
	}
	if domain == newDomain {
		return nil
	}
	if _, _, err := org.FindReputation(newDomain); err == nil {
		return fmt.Errorf("reputation %q already exists", newDomain)
	}

	rep.Domain = newDomain
	rep.UpdatedAt = time.Now().Unix()
	org.SortReputations()
	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("reputation %q has been updated to %q", domain, newDomain))
	return nil
}
