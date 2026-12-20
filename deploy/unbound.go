package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployUnboundDescribe = `Deploy Unbound on the organization's mail server

The command applies the common system infrastructure before configuring the DNS resolver.`

func DeployUnboundCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "11-unbound",
		Short: "Deploy the Unbound DNS resolver",
		Long:  deployUnboundDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployUnboundRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployUnboundRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

	if ui.Dry() {
		ui.DryShow("deploying unbound")
		return nil
	}

	if err := SendHello(ctx, dctx); err == nil && dctx.AppReady {
		ui.Verified(fmt.Sprintf("deploying to server %s (%s)", srv.FQDN(), srv.IPv4Addr))
	} else {
		if err := deploySystemRun(ctx, dctx, false); err != nil {
			return err
		}
	}

	// The configuration for unbound itself.
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("unbound", "unbound.conf.d", "gd-tools.conf"),
		Content: render.Parse("unbound/gd-tools.conf", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	// The cloud config to let unbound manage /etc/hosts.
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("cloud", "cloud.cfg.d", "99-disable-hosts.cfg"),
		Content: render.Parse("unbound/disable-hosts.cfg", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "systemd-resolved",
	})

	// The new /etc/hosts managed by gd-tools.
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("hosts"),
		Content: render.Parse("unbound/hosts.debian", srv),
		Backup:  true,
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
	}

	return nil
}
