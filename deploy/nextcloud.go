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

const deployNextcloudDescribe = `Deploy a Nextcloud instance on its hosting server

Provide the instance FQDN.
The command starts the stack, reconciles Nextcloud and its resources, then
activates Caddy after local readiness succeeds.
Use --pull to refresh the configured image tags before starting the stack.`

func DeployNextcloudCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Deploy a Nextcloud instance",
		Long:  deployNextcloudDescribe,
		Args:  cobra.ExactArgs(1),
		// N.B. the optional instance has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployNextcloudRun(cmd.Context(), dctx)
		},
		ValidArgsFunction: org.CompleteNextclouds,
	}

	return cmd
}

func deployNextcloudRun(ctx context.Context, dctx *DeployContext) error {
	if ui.Dry() {
		ui.DryShow("deploying Nextcloud " + dctx.Nextcloud.FQDN())
	} else {
		if err := DeployPrepare(ctx, dctx); err != nil {
			return err
		}
		if !dctx.SystemOK {
			return fmt.Errorf("the system is not ready for deployment")
		}
	}

	if err := nextcloudDNS(ctx, dctx); err != nil {
		return err
	}

	if err := nextcloudCompose(ctx, dctx); err != nil {
		return err
	}

	if err := nextcloudCaddy(ctx, dctx); err != nil {
		return err
	}

	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func nextcloudDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	nxt := dctx.Nextcloud

	if ui.Dry() {
		ui.DryShow("deploying DNS for Nextcloud")
		return nil
	}

	if dctx.SkipDNS {
		ui.Action("skipping DNS for Nextcloud deployment")
		return nil
	}

	if err := dns.SetCNAME(ctx, nxt.Provider, nxt.DomainName, nxt.HostName, srv.FQDN()); err != nil {
		return err
	}

	if err := DeployCertificate(ctx, dctx, "caddy", nxt.Provider, nxt.FQDN()); err != nil {
		return err
	}

	return nil
}

func nextcloudCompose(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	nxt := dctx.Nextcloud
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Compose for Nextcloud")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(nxt.FQDN()),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskCompose,
		Path:    lyt.DataPath(nxt.FQDN(), "compose.yaml"),
		Content: render.Parse("nextcloud/compose.yaml", nxt),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func nextcloudCaddy(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	nxt := dctx.Nextcloud
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Caddy for Nextcloud")
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(nxt.FQDN()) + ".caddy",
		Content: render.Parse("nextcloud/caddy", nxt),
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
