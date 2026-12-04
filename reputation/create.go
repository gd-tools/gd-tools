package reputation

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createReputationDescribe = `Create a new domain reputation.

A domain reputation defines a spam score offset for inbound mail from the
specified domain on the organization's mail server.`

// CreateReputationCommand provides the 'create reputation' command.
func CreateReputationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reputation <domain>",
		Short: "Create a spam score offset for an inbound domain",
		Long:  createReputationDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createReputationRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

// createReputationRun creates a new reputation in the repository.
func createReputationRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if org.MailServer == nil {
		return fmt.Errorf("no mail server - check 'gdt create server'")
	}

	domain := args[0]
	if err := resource.ValidateDomainName(&domain); err != nil {
		return err
	}

	now := time.Now().Unix()
	rep := resource.Reputation{
		Layout:       org.Layout,
		Organization: org,
		Server:       org.MailServer,
		CreatedAt:    now,
		UpdatedAt:    now,
		Domain:       domain,
	}

	if _, _, err := org.FindReputation(domain); err == nil {
		return fmt.Errorf("reputation %q already exists", domain)
	}

	ui.Action(fmt.Sprintf("creating reputation %q", domain))

	org.Reputations = append(org.Reputations, rep)
	org.SortReputations()

	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("reputation %q has been created", rep.Domain))

	return nil
}
