package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDirectoriesDescribe = `Create the common system directories on the current server

The command applies the basic system setup first.
The directories are used by applications, services and backups.`

func DeployDirectoriesCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "02-directories",
		Short: "Deploy common system directories",
		Long:  deployDirectoriesDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployDirectoriesRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployDirectoriesRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	lyt := dctx.Layout
	req := protocol.Request{}

	if err := deployBasicsRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying directories")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.RunPath("gd-tools"),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.HooksPath(),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.LogsPath(),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.EtcPath("systemd", "resolved.conf.d"),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("systemd", "resolved.conf.d", "gd-tools.conf"),
		Content: render.Parse("system/resolv.conf", nil),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "systemd-resolved",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
