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
Use --pull to refresh the configured image tags before starting the stack.
Use WordPress itself for updates to the core files and database schema.`

func DeployWordPressCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "wordpress <fqdn>",
		Short: "Deploy a WordPress instance",
		Long:  deployWordPressDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployWordPressRun(cmd.Context(), dctx)
		},
		ValidArgsFunction: org.CompleteWordPresses,
	}

	cmd.Flags().BoolVar(&dctx.Pull, FlagPull, false, appPullHelp)

	return cmd
}

func deployWordPressRun(ctx context.Context, dctx *DeployContext) error {
	if ui.Dry() {
		ui.DryShow("deploying WordPress " + dctx.WordPress.FQDN())
		return nil
	}

	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := wordpressDNS(ctx, dctx); err != nil {
		return err
	}

	if err := wordpressFiles(ctx, dctx); err != nil {
		return err
	}

	if err := wordpressStart(ctx, dctx); err != nil {
		return fmt.Errorf("start WordPress containers: %w", err)
	}

	wpr := dctx.WordPress
	if _, err := Send(ctx, dctx, &protocol.Request{WordPress: &protocol.WordPress{
		FQDN: wpr.FQDN(), PublicHost: wpr.LinkName(), Port: wpr.Port,
	}}); err != nil {
		return err
	}

	wordpressCaddy(dctx)
	return restartServices(ctx, dctx)
}

func wordpressDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	wpr := dctx.WordPress

	if dctx.SkipDNS {
		ui.Action("skipping DNS for WordPress deployment")
		return nil
	}

	opts := dns.OptionsDNS{
		Provider: wpr.Provider,
	}

	if err := dns.SetCNAME(ctx, opts, wpr.DomainName, wpr.HostName, srv.FQDN()); err != nil {
		return err
	}

	if wpr.IsWWW() {
		if err := dns.SetA(ctx, opts, wpr.DomainName, "@", srv.IPv4Addr); err != nil {
			return err
		}
		if err := dns.SetAAAA(ctx, opts, wpr.DomainName, "@", srv.IPv6Addr); err != nil {
			return err
		}
	}

	return nil
}

func wordpressFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	wpr := dctx.WordPress
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(wpr.FQDN()),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(wpr.FQDN(), "compose.yaml"),
		Content: render.Parse("wordpress/compose.yaml", wpr),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(wpr.FQDN(), "ready.php"),
		Content: render.Load("wordpress/ready.php"),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	data := struct {
		Path string
	}{
		Path: lyt.DataPath(wpr.FQDN()),
	}
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.BinPath(wpr.Short),
		Content: render.Parse("docker/short", data),
		Mode:    0o700,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func wordpressStart(ctx context.Context, dctx *DeployContext) error {
	wpr := dctx.WordPress
	req := protocol.Request{Compose: &protocol.Compose{
		Path:    dctx.Layout.DataPath(wpr.FQDN()),
		FQDN:    wpr.FQDN(),
		Project: wpr.Short,
		Pull:    dctx.Pull,
	}}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func wordpressCaddy(dctx *DeployContext) {
	lyt := dctx.Layout
	wpr := dctx.WordPress

	dctx.caddyFiles = append(dctx.caddyFiles, protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitePath(wpr.FQDN()),
		Content: render.Parse("wordpress/caddy", wpr),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "caddy",
	})
}
