package deploy

import (
	"context"
	"fmt"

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
		// N.B. the instance has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployRedirectRun(cmd.Context(), dctx)
		},
		ValidArgsFunction: org.CompleteRedirects,
	}

	return cmd
}

func deployRedirectRun(ctx context.Context, dctx *DeployContext) error {
	if ui.Dry() {
		ui.DryShow("deploying redirect " + dctx.Redirect.FQDN())
	} else {
		if err := DeployPrepare(ctx, dctx); err != nil {
			return err
		}
		if !dctx.SystemOK {
			return fmt.Errorf("the system is not ready for deployment")
		}
	}

	if err := redirectDNS(ctx, dctx); err != nil {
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

	if ui.Dry() {
		ui.DryShow("deploying DNS for redirect")
		return nil
	}

	if dctx.SkipDNS {
		ui.Action("skipping DNS for redirect deployment")
		return nil
	}

	if err := dns.SetCNAME(ctx, rdr.Provider, rdr.DomainName, rdr.HostName, srv.FQDN()); err != nil {
		return err
	}

	domains := []string{rdr.FQDN()}
	if rdr.IsWWW() {
		domains = append(domains, rdr.DomainName)

		if err := dns.SetA(ctx, rdr.Provider, rdr.DomainName, "@", srv.IPv4Addr); err != nil {
			return err
		}
		if err := dns.SetAAAA(ctx, rdr.Provider, rdr.DomainName, "@", srv.IPv6Addr); err != nil {
			return err
		}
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

	if ui.Dry() {
		ui.DryShow("deploying Caddy for redirect")
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(rdr.FQDN()) + ".caddy",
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
