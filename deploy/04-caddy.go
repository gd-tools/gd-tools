package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployCaddyDescribe = `Deploy the Caddy reverse proxy server

Use --server to select the server. Default is env(GDT_SERVER).
Configure the Caddy package installed during basic system setup.
Generate the applicable reverse-proxy and site configuration.`

func DeployCaddyCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "04-caddy",
		Short: "Deploy the Caddy reverse proxy server",
		Long:  deployCaddyDescribe,
		Args:  cobra.NoArgs,
		// the server has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployCaddyRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployCaddyRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployDNSRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := caddyCertificate(ctx, dctx); err != nil {
		return err
	}

	if err := caddyFiles(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func caddyCertificate(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	if dctx.SkipDNS {
		ui.Skip("skipping server Caddy certificate")
		return nil
	}
	if ui.Dry() {
		ui.DryShow("deploying server Caddy certificate")
		return nil
	}

	if srv.FQDN() == org.MailFQDN() {
		return nil // Certificate will be managed by 16-postfix
	}

	if err := DeployCertificate(ctx, dctx, "caddy", srv.Provider, srv.FQDN()); err != nil {
		return err
	}

	return nil
}

func caddyFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying server Caddy files")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.CaddySitesPath(),
		DirMode: 0o750,
		User:    "root",
		Group:   "caddy",
	})

	if srv.FQDN() != org.MailFQDN() {
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.CaddySitesPath(srv.FQDN() + ".caddy"),
			Content: render.Parse("system/apps.caddy", srv),
			Mode:    0o640,
			User:    "root",
			Group:   "caddy",
			Service: "caddy",
		})
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("caddy", "Caddyfile"),
		Content: render.Load("caddy/Caddyfile"),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "caddy",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
