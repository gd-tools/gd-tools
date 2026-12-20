package deploy

import (
	"context"

	"github.com/spf13/cobra"
)

const deployEmailDescribe = `Deploy email infrastructure on the organization's mail server

The command deploys the complete system and mail infrastructure stack.`

func DeployEmailCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "email",
		Short: "Deploy system and email infrastructure",
		Long:  deployEmailDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployEmailRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployEmailRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployWebmailRun(ctx, dctx, false); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
