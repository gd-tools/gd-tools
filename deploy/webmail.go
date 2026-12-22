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

const deployWebmailDescribe = `Deploy Roundcube webmail on the organization's mail server

The command configures webmail for a given or all email domains.`

func DeployWebmailCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "18-webmail [domain]",
		Short: "Deploy Roundcube webmail",
		Long:  deployWebmailDescribe,
		Args:  cobra.MaximumNArgs(1),
		// N.B. the optional domain has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployWebmailRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	return cmd
}

func deployWebmailRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	org := dctx.Organization

	if err := deployRspamdRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying webmail")
		return nil
	}

	if dctx.Domain != nil {
		dom := dctx.Domain
		if err := webmailDomain(ctx, dctx, dom); err != nil {
			return err
		}
		dctx.Domain = dom
	} else {
		for index := range org.Domains {
			if err := webmailDomain(ctx, dctx, &org.Domains[index]); err != nil {
				return err
			}
		}
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func webmailDomain(ctx context.Context, dctx *DeployContext, dom *resource.Domain) error {
	dctx.Domain = dom
	defer func() {
		dctx.Domain = nil
	}()

	if err := webmailDomainDNS(ctx, dctx); err != nil {
		return err
	}

	if err := webmailDomainFiles(ctx, dctx); err != nil {
		return err
	}

	if err := webmailDomainCompose(ctx, dctx); err != nil {
		return err
	}

	if err := webmailDomainCaddy(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func webmailDomainDNS(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server
	dom := dctx.Domain

	if dctx.SkipDNS {
		ui.Action("skipping DNS for webmail deployment")
		return nil
	}

	if err := dns.SetCNAME(ctx, dom.Provider, dom.DomName, org.WebmailHost, srv.FQDN()); err != nil {
		return err
	}

	if err := DeployCertificate(ctx, dctx, "caddy", dom.Provider, dom.WebmailFQDN()); err != nil {
		return err
	}

	return nil
}

func webmailDomainFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	if dom.LogoFile != "" {
		logoData, err := LoadLogo(lyt, dom.LogoFile, 512)
		if err != nil {
			return err
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.ComposePath("logo.png"),
			Content: logoData,
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.ComposePath("branding.php"),
			Content: render.Parse("webmail/branding.php", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.BinPath(dom.Webmail.Short),
		Content: render.Parse("docker/short", dom),
		Mode:    0o700,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func webmailDomainCompose(ctx context.Context, dctx *DeployContext) error {
	dom := dctx.Domain
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskCompose,
		Path:    dom.ComposePath("compose.yaml"),
		Content: render.Parse("webmail/compose.yaml", dom),
		Pull:    dctx.Upgrade,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	// N.B. The data directory will be created by the docker compose command

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func webmailDomainCaddy(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(dom.WebmailFQDN() + ".caddy"),
		Content: render.Parse("webmail/caddy", dom),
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
