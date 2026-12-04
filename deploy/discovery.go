package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDiscoveryDescribe = `Deploy email client auto-configuration.

The command prepares the mail server through Unbound and publishes the
discovery resources.`

func DeployDiscoveryCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "12-discovery",
		Short: "Deploy email client auto-configuration",
		Long:  deployDiscoveryDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployDiscoveryRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployDiscoveryRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

	if err := deployUnboundRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying mail discovery")
		return nil
	}

	for _, dom := range dctx.Organization.Domains {
		req := protocol.Request{}

		req.AddDirectory(protocol.Directory{
			Path:    dom.DiscoveryPath(),
			DirMode: 0o755,
			User:    "root",
			Group:   "root",
		})

		req.AddDirectory(protocol.Directory{
			Path:    dom.DiscoveryPath("mail"),
			DirMode: 0o755,
			User:    "root",
			Group:   "root",
		})

		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.DiscoveryPath("mail", "config-v1.1.xml"),
			Content: render.Parse("discovery/autoconfig.xml", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})

		req.AddDirectory(protocol.Directory{
			Path:    dom.DiscoveryPath("Autodiscover"),
			DirMode: 0o755,
			User:    "root",
			Group:   "root",
		})

		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.DiscoveryPath("Autodiscover", "Autodiscover.xml"),
			Content: render.Parse("discovery/Autodiscover.xml", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})

		req.AddDirectory(protocol.Directory{
			Path:    dom.DiscoveryPath(".well-known"),
			DirMode: 0o755,
			User:    "root",
			Group:   "root",
		})

		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.DiscoveryPath(".well-known", "mta-sts.txt"),
			Content: render.Parse("discovery/mta-sts.txt", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})

		if _, err := Send(ctx, dctx, &req); err != nil {
			return err
		}
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}
