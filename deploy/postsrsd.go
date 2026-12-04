package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployPostSRSdDescribe = `Deploy sender rewriting for forwarded email.

The command prepares DKIM signing and configures PostSRSd to rewrite
envelope sender addresses.`

func DeployPostSRSdCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "14-postsrsd",
		Short: "Deploy sender rewriting (SRS)",
		Long:  deployPostSRSdDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployPostSRSdRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployPostSRSdRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

	if err := deployOpenDKIMRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying postSRSd")
		return nil
	}

	if err := postSRSdDownload(ctx, dctx); err != nil {
		return err
	}

	if err := postSRSdExtract(ctx, dctx); err != nil {
		return err
	}

	if err := postSRSdUser(ctx, dctx); err != nil {
		return err
	}

	if err := postSRSdConfig(ctx, dctx); err != nil {
		return err
	}

	if err := postSRSdService(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func postSRSdDownload(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDownload(srv.PostSRSdDownload)

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postSRSdExtract(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(srv.PostSRSdDownload.Directory),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddDirectory(protocol.Directory{
		Path:     lyt.DownloadsPath(srv.PostSRSdDownload.Filename),
		Target:   lyt.DataPath(srv.PostSRSdDownload.Directory, "usr"),
		DirMode:  0o755,
		FileMode: 0o644,
		User:     "root",
		Group:    "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskMeta,
		Path:    lyt.DataPath(srv.PostSRSdDownload.Directory, "usr", "local", "sbin", "postsrsd"),
		Mode:    0o755,
		User:    "root",
		Group:   "root",
		Service: "postsrsd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postSRSdUser(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	req := protocol.Request{}

	req.SystemUser = &protocol.SystemUser{
		Name:    "postsrsd",
		Comment: "PostSRSd user",
		System:  true,
		Shell:   "/usr/sbin/nologin",
		HomeDir: lyt.VarPath("lib", "postsrsd"),
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postSRSdConfig(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.VarPath("lib", "postsrsd", "chroot"),
		DirMode: 0o755,
		User:    "postsrsd",
		Group:   "postsrsd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.VmailPath("postsrsd.secret"),
		Content: []byte(org.PostSRSdSecret),
		Mode:    0o600,
		User:    "postsrsd",
		Group:   "postsrsd",
		Service: "postsrsd",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.VmailPath("postsrsd.conf"),
		Content: render.Parse("postsrsd/postsrsd.conf", srv),
		Mode:    0o600,
		User:    "postsrsd",
		Group:   "postsrsd",
		Service: "postsrsd",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postSRSdService(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskService,
		Path:    lyt.ServicePath("postsrsd.service"),
		Content: render.Parse("postsrsd/postsrsd.service", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	base := srv.PostSRSdDownload.Directory
	req.AddFile(protocol.File{
		Task:   protocol.FileTaskSymlink,
		Path:   lyt.BinPath("postsrsd"),
		Target: lyt.DataPath(base, "usr/local/sbin/postsrsd"),
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
