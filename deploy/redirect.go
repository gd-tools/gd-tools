package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployRedirectDescribe = `Deploy a web redirect on its hosting server

Provide the redirect FQDN.
A www redirect uses the domain apex as its canonical address.`

func DeployRedirectCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "redirect <fqdn>",
		Short: "Deploy a web redirect",
		Long:  deployRedirectDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployRedirectRun(cmd.Context(), dctx)
		},
		ValidArgsFunction: org.CompleteRedirects,
	}

	return cmd
}

func deployRedirectRun(ctx context.Context, dctx *DeployContext) error {
	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying redirect " + dctx.Redirect.FQDN())
		return nil
	}

	if err := redirectDNS(ctx, dctx); err != nil {
		return err
	}

	if err := redirectCertificate(ctx, dctx); err != nil {
		return err
	}

	if err := redirectCaddy(ctx, dctx); err != nil {
		return err
	}

	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func redirectDNS(ctx context.Context, dctx *DeployContext) error {
	rdr := dctx.Redirect
	srv := dctx.Server

	if dctx.SkipDNS {
		ui.Action("skipping DNS for redirect deployment")
		return nil
	}

	opts := dns.OptionsDNS{
		Provider: rdr.Provider,
	}

	if err := dns.SetCNAME(ctx, opts, rdr.DomainName, rdr.HostName, srv.FQDN()); err != nil {
		return err
	}

	if rdr.IsWWW() {
		if err := dns.SetA(ctx, opts, rdr.DomainName, "@", srv.IPv4Addr); err != nil {
			return err
		}
		if err := dns.SetAAAA(ctx, opts, rdr.DomainName, "@", srv.IPv6Addr); err != nil {
			return err
		}
	}

	return nil
}

func redirectCertificate(ctx context.Context, dctx *DeployContext) error {
	rdr := dctx.Redirect

	domains := []string{rdr.FQDN()}
	if rdr.IsWWW() {
		domains = append(domains, rdr.DomainName)
	}

	if err := DeployCertificate(ctx, dctx, "caddy", rdr.Provider, domains...); err != nil {
		return err
	}

	return nil
}

func redirectCaddy(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	rdr := dctx.Redirect
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitePath(rdr.FQDN()),
		Content: render.Parse("redirect/caddy", rdr),
		Mode:    0o640,
		User:    "root",
		Group:   "caddy",
		Service: "caddy",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
