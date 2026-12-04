package reputation

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showReputationDescribe = `List the domains configured for an inbound mail reputation adjustment.

These domains use the organization's configured spam score offset.`

// ShowReputationCommand provides the 'show reputation' command.
func ShowReputationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reputation",
		Short: "Show configured reputations",
		Long:  showReputationDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return showReputationRun(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func showReputationRun(_ *layout.Layout, cmd *cobra.Command) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(org.Reputations) == 0 {
		ui.Println("there are no reputations")
		return nil
	}

	for _, reputation := range org.Reputations {
		ui.Println(reputation.Domain)
	}

	return nil
}
