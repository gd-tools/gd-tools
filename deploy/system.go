package deploy

import (
	"context"

	"github.com/spf13/cobra"
)

const deploySystemDescribe = `Deploy the common infrastructure on the given server

The command runs through the Borg backup step, then applies service reloads and firewall rules.`

func DeploySystemCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "system",
		Short: "Deploy system infrastructure upto backup",
		Long:  deploySystemDescribe,
		Args:  cobra.NoArgs,
		// N.B. the server has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deploySystemRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deploySystemRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployBackupRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := updateFirewall(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
