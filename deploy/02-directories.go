package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDirectoriesDescribe = `Create the directories used for gd-tools

Use --server to select the server. Default is env(GDT_SERVER).
The directories are used by applications, services and backups.`

func DeployDirectoriesCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "02-directories",
		Short: "`Create the directories used for gd-tools",
		Long:  deployDirectoriesDescribe,
		Args:  cobra.NoArgs,
		// the server has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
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
		ui.DryShow("deploying basic gd-tools directories")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.RunPath("gd-tools"),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DownloadsPath(),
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
