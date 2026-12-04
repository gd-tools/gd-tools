package deploy

import (
	"context"

	"github.com/spf13/cobra"
)

const deployEmailDescribe = `Deploy email infrastructure on the organization's mail server.

The command deploys the complete system and mail stack through Roundcube.
The agent activates Postfix and Dovecot once the required TLS certificates
are available. Repeat this command if the configuration transfer fails.`

func DeployEmailCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "email",
		Short: "Deploy system and email infrastructure",
		Long:  deployEmailDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployEmailRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployEmailRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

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
