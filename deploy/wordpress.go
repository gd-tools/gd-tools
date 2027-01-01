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

const deployWordPressDescribe = `Deploy a WordPress instance on its hosting server

Provide the instance FQDN.
The command starts the stack and activates Caddy.
Complete the first-time setup in the browser at the public WordPress URL.
Use --update to refresh the configured image tags before starting the stack.
Use WordPress itself for updates to the core files and database schema.`

func DeployWordPressCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Deploy a WordPress instance",
		Long:  deployWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		// the instance has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployWordPressRun(cmd.Context(), dctx)
		},
		ValidArgsFunction: org.CompleteWordPresses,
	}

	return cmd
}

func deployWordPressRun(ctx context.Context, dctx *DeployContext) error {
	if ui.Dry() {
		ui.DryShow("deploying WordPress " + dctx.WordPress.FQDN())
	} else {
		if err := DeployPrepare(ctx, dctx); err != nil {
			return err
		}
		if !dctx.EmailOK {
			return fmt.Errorf("the system is not ready for deployment")
		}
	}

	if err := wordpressDNS(ctx, dctx); err != nil {
		return err
	}

	if err := wordpressFiles(ctx, dctx); err != nil {
		return err
	}

	if err := wordpressCompose(ctx, dctx); err != nil {
		return err
	}

	if err := wordpressCaddy(ctx, dctx); err != nil {
		return err
	}

	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func wordpressDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	wpr := dctx.WordPress

	if ui.Dry() {
		ui.DryShow("deploying WordPress DNS for" + wpr.FQDN())
		return nil
	}
	if dctx.SkipDNS {
		ui.Action("skipping WordPress DNS for " + wpr.FQDN())
		return nil
	}

	if err := dns.SetCNAME(ctx, wpr.Provider, wpr.DomainName, wpr.HostName, srv.FQDN()); err != nil {
		return err
	}

	domains := []string{wpr.FQDN()}
	if wpr.IsWWW() {
		domains = append(domains, wpr.DomainName)

		if err := dns.SetA(ctx, wpr.Provider, wpr.DomainName, "@", srv.IPv4Addr); err != nil {
			return err
		}
		if err := dns.SetAAAA(ctx, wpr.Provider, wpr.DomainName, "@", srv.IPv6Addr); err != nil {
			return err
		}
	}

	if err := DeployCertificate(ctx, dctx, "caddy", wpr.Provider, domains...); err != nil {
		return err
	}

	return nil
}

func wordpressFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	wpr := dctx.WordPress
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying files for WordPress")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(wpr.FQDN()),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(wpr.FQDN(), "mu-plugins"),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(wpr.FQDN(), "ready.php"),
		Content: render.Parse("wordpress/ready.php", wpr),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(wpr.FQDN(), "mu-plugins", "smtp.php"),
		Content: render.Parse("wordpress/smtp.php", wpr),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(wpr.FQDN(), ".env"),
		Content: render.Parse("wordpress/dot.env", wpr),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func wordpressCompose(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	wpr := dctx.WordPress
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Docker for WordPress")
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskCompose,
		Path:    lyt.DataPath(wpr.FQDN(), "compose.yaml"),
		Content: render.Parse("wordpress/compose.yaml", wpr),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func wordpressCaddy(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	wpr := dctx.WordPress
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Caddy for WordPress")
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(wpr.FQDN()) + ".caddy",
		Content: render.Parse("wordpress/caddy", wpr),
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
