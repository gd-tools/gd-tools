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

const deployDiscoveryDescribe = `Deploy email client auto-configuration

The command publishes the discovery resources for a given or all domains.`

func DeployDiscoveryCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "12-discovery [domain]",
		Short: "Deploy email client auto-configuration",
		Long:  deployDiscoveryDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				dom, _, err := org.FindDomain(args[0])
				if err != nil {
					return err
				}
				dctx.Domain = dom
			}
			return deployDiscoveryRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	return cmd
}

func deployDiscoveryRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	org := dctx.Organization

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

	if dctx.Domain != nil {
		if err := discoveryDomain(ctx, dctx); err != nil {
			return err
		}
	} else {
		defer func() {
			dctx.Domain = nil
		}()

		for index := range dctx.Organization.Domains {
			dctx.Domain = &org.Domains[index]
			if err := discoveryDomain(ctx, dctx); err != nil {
				return err
			}
		}
		dctx.Domain = nil
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func discoveryDomain(ctx context.Context, dctx *DeployContext) error {
	if err := discoveryDomainDNS(ctx, dctx); err != nil {
		return err
	}

	if err := discoveryDomainCertificate(ctx, dctx); err != nil {
		return err
	}

	if err := discoveryDomainFiles(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func discoveryDomainDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	dom := dctx.Domain

	if dctx.SkipDNS {
		ui.Skip("skipping DNS for discovery deployment")
		return nil
	}

	opts := dns.OptionsDNS{
		Provider: dom.Provider,
	}

	for _, host := range resource.DiscoveryHosts {
		if err := dns.SetCNAME(ctx, opts, dom.DomName, host, srv.FQDN()); err != nil {
			return err
		}
	}

	if err := dns.SetSTS(ctx, opts, dom.DomName); err != nil {
		return err
	}

	return nil
}

func discoveryDomainCertificate(ctx context.Context, dctx *DeployContext) error {
	dom := dctx.Domain

	if dctx.SkipDNS {
		ui.Skip("skipping certificate for discovery deployment")
		return nil
	}

	if err := DeployCertificate(ctx, dctx, "caddy", dom.Provider, dom.DiscoveryFQDNs()...); err != nil {
		return err
	}

	return nil
}

func discoveryDomainFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	dom := dctx.Domain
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

	site := protocol.MakeFQDN(resource.DiscoveryHosts[0], dom.DomName)
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(site + ".caddy"),
		Content: render.Parse("discovery/caddy", dom),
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
