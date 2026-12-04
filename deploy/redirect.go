package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployRedirectDescribe = `Deploy a web redirect on its hosting server.

Provide the redirect FQDN.
A www redirect uses the domain apex as its canonical address.
The command reconciles DNS and installs and reloads the Caddy site.`

func DeployRedirectCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "redirect <fqdn>",
		Short: "Deploy a web redirect",
		Long:  deployRedirectDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return dctx.finishAppDeployment(deployRedirectRun(cmd.Context(), dctx))
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteRedirects
	}
	return cmd
}

func deployRedirectRun(ctx context.Context, dctx *DeployContext) error {
	if err := deployCaddyPrerequisites(ctx, dctx); err != nil {
		return err
	}
	if ui.Dry() {
		ui.DryShow("deploying redirect " + dctx.Redirect.FQDN())
		return nil
	}
	if err := redirectDNS(ctx, dctx); err != nil {
		return err
	}

	dctx.caddyFiles = append(dctx.caddyFiles, redirectSiteFile(dctx.Layout, dctx.Server, dctx.Redirect))
	return restartServices(ctx, dctx)
}

func redirectDNS(ctx context.Context, dctx *DeployContext) error {
	rdr := dctx.Redirect
	srv := dctx.Server
	opts := dns.OptionsDNS{Provider: rdr.Provider, SkipDNS: dctx.SkipDNS, SkipMX: dctx.SkipMX}
	return reconcilePublicDNS(ctx, opts, publicSiteDNS(srv, rdr.DomainName, rdr.FQDN(), rdr.LinkName())...)
}

func redirectSiteFile(lyt *layout.Layout, srv *resource.Server, rdr *resource.Redirect) protocol.File {
	return protocol.File{
		Task:      protocol.FileTaskWrite,
		Path:      lyt.CaddySitePath(rdr.FQDN()),
		Content:   render.Parse("redirect/caddy", rdr),
		PublicDNS: publicSiteDNS(srv, rdr.DomainName, rdr.FQDN(), rdr.LinkName()),
		Mode:      0o644,
		User:      "root",
		Group:     "root",
		Service:   "caddy",
	}
}
