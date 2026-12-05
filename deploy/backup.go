package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployBackupDescribe = `Deploy the Borg backup infrastructure on the current server.

The command prepares the system through Caddy, installs the backup scripts
and schedules backups.`

func DeployBackupCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "05-backup",
		Short: "Deploy the Borg backup infrastructure",
		Long:  deployBackupDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployBackupRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployBackupRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}

	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying backup")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.BackupPath(),
		DirMode: 0o700,
		User:    "root",
		Group:   "root",
	})

	bbFiles := []string{
		"bb.check",
		"bb.delete",
		"bb.exec",
		"bb.info",
		"bb.list",
		"bb.mount",
	}

	for _, name := range bbFiles {
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.BinPath(name),
			Content: render.Parse("backup/"+name, srv),
			Mode:    0o500,
			User:    "root",
			Group:   "root",
		})
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("cron.d", "borg-backup"),
		Content: []byte(srv.BackupCronLine()),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
		if err := updateFirewall(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
