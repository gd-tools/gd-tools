package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

var (
	webmFlagFiles bool
)

const deployWebmailDescribe = `Deploy Roundcube webmail on the organization's mail server.

The command prepares the mail server through Rspamd and configures webmail
for the applicable email domains.`

func DeployWebmailCmd(dctx *DeployContext) *cobra.Command {
	webmailCmd := &cobra.Command{
		Use:   "18-webmail",
		Short: "Deploy Roundcube webmail",
		Long:  deployWebmailDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployWebmailRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	flags := webmailCmd.Flags()
	flags.BoolVar(&webmFlagFiles, "files", false, "stop after DNS configuration and file generation")

	return webmailCmd
}

func deployWebmailRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if !dctx.IsMailServer() {
		return ErrOnlyOnMailServer
	}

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
			Task:      protocol.FileTaskWrite,
			Path:      dctx.Layout.CaddySitePath(dctx.Domain.WebmailSiteName()),
			Content:   render.Parse("webmail/caddy", dctx.Domain),
			PublicDNS: []protocol.PublicDNS{publicHost(dctx.Server, dctx.Domain.DomName, dctx.Domain.WebmailFQDN())},
			Mode:      0o644,
			User:      "root",
			Group:     "root",
			Service:   "caddy",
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
	srv := dctx.Server
	dom := dctx.Domain

	opts := dns.OptionsDNS{
		Provider: dom.Provider,
		SkipDNS:  dctx.SkipDNS,
		SkipMX:   dctx.SkipMX,
	}

	if err := reconcilePublicDNS(ctx, opts, publicHost(srv, dom.DomName, dom.WebmailFQDN())); err != nil {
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
