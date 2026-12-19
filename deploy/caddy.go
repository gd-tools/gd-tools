package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployCaddyDescribe = `Deploy Caddy on a given or the current server

Use the Caddy package installed during basic system setup.
Generate the applicable reverse-proxy and site configuration.`

func DeployCaddyCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "04-caddy",
		Short: "Deploy the Caddy reverse proxy server",
		Long:  deployCaddyDescribe,
		Args:  cobra.NoArgs,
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

	if ui.Dry() {
		ui.DryShow("deploying Caddy")
		return nil
	}

	srv := dctx.Server

	domains := []string{srv.FQDN()}
	if err := DeployCertificate(ctx, dctx, "caddy", srv.Provider, domains...); err != nil {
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

func caddyFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.CaddySitesPath(),
		DirMode: 0o750,
		User:    "root",
		Group:   "caddy",
	})

	if !dctx.IsMailServer() {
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

func baseCaddySites(dctx *DeployContext) []protocol.File {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	var sites []protocol.File

	if dctx.IsMailServer() {
		for index := range org.Domains {
			dom := &org.Domains[index]

			sites = append(sites, protocol.File{
				Task:    protocol.FileTaskWrite,
				Path:    lyt.CaddySitePath(dom.DiscoverySiteName()),
				Content: render.Parse("discovery/caddy", dom),
				Mode:    0o644,
				User:    "root",
				Group:   "root",
				Service: "caddy",
			})

			sites = append(sites, protocol.File{
				Task:    protocol.FileTaskWrite,
				Path:    lyt.CaddySitePath(dom.SelfcareSiteName()),
				Content: render.Parse("selfcare/caddy", dom),
				Mode:    0o644,
				User:    "root",
				Group:   "root",
				Service: "caddy",
			})
		}
	} else {
		sites = append(sites, protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.CaddySitePath(srv.FQDN()),
			Content: render.Parse("system/apps.caddy", srv),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
			Service: "caddy",
		})
	}

	return sites
}
