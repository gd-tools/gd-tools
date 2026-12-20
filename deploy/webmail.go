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

var (
	webmFlagFiles bool
)

const deployWebmailDescribe = `Deploy Roundcube webmail on the organization's mail server

The command configures webmail for a given or all email domains.`

func DeployWebmailCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	webmailCmd := &cobra.Command{
		Use:   "18-webmail [domain]",
		Short: "Deploy Roundcube webmail",
		Long:  deployWebmailDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployWebmailRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	flags := webmailCmd.Flags()
	flags.BoolVar(&webmFlagFiles, "files", false, "stop after DNS configuration and file generation")

	return webmailCmd
}

func deployWebmailRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployRspamdRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying webmail")
		return nil
	}

	org := dctx.Organization
	for index := range org.Domains {
		dctx.Domain = &org.Domains[index]
		dctx.Domain.Layout = dctx.Layout
		dctx.Server = dctx.Domain.Server

		if err := webmailDNS(ctx, dctx); err != nil {
			return err
		}
		if err := webmailFiles(ctx, dctx); err != nil {
			return err
		}
		if webmFlagFiles {
			continue
		}

		if err := webmailCompose(ctx, dctx); err != nil {
			return err
		}

		dctx.caddyFiles = append(dctx.caddyFiles, protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dctx.Layout.CaddySitePath(dctx.Domain.WebmailSiteName()),
			Content: render.Parse("webmail/caddy", dctx.Domain),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
			Service: "caddy",
		})
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func webmailDNS(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server
	dom := dctx.Domain

	if dctx.SkipDNS {
		ui.Action("skipping DNS for webmail deployment")
		return nil
	}

	opts := dns.OptionsDNS{
		Provider: dom.Provider,
	}

	if err := dns.SetCNAME(ctx, opts, dom.DomName, org.WebmailHost, srv.FQDN()); err != nil {
		return err
	}

	return nil
}

func webmailFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    dom.WebmailPath("compose.yaml"),
		Content: render.Parse("webmail/compose.yaml", dom),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	data := struct {
		Path string
	}{
		Path: dom.WebmailPath(),
	}
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.BinPath(dom.Webmail.Short),
		Content: render.Parse("docker/short", data),
		Mode:    0o700,
		User:    "root",
		Group:   "root",
	})

	if dom.LogoFile != "" {
		logoData, err := LoadLogo(lyt, dom.LogoFile, 512)
		if err != nil {
			return err
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.WebmailPath("logo.png"),
			Content: logoData,
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.WebmailPath("branding.php"),
			Content: render.Parse("webmail/branding.php", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
	}

	// N.B. The data directory will be created by the docker compose command

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func webmailCompose(ctx context.Context, dctx *DeployContext) error {
	dom := dctx.Domain
	req := protocol.Request{}

	req.Compose = &protocol.Compose{
		Path:  dom.WebmailPath(),
		Pull:  true,
		Build: false,
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
