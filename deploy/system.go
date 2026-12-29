package deploy

import (
	"context"

	"github.com/spf13/cobra"
)

const deploySystemDescribe = `Deploy the common server infrastructure

Use --server to select the server. Default is env(GDT_SERVER).
The command the steps common for any server, then applies service reloads and firewall rules.`

func DeploySystemCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "system",
		Short: "`Deploy the common server infrastructure",
		Long:  deploySystemDescribe,
		Args:  cobra.NoArgs,
		// the server has been selected in deployConfigure()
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
