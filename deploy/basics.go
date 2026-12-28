package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployBasicsDescribe = `Apply basic operating system settings on a given server

Use --server to select the server. Default is env(GDT_SERVER).
The command prepares the deployment agent before it runs.`

func DeployBasicsCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "01-basics",
		Short: "Deploy basic system settings",
		Long:  deployBasicsDescribe,
		Args:  cobra.NoArgs,
		// the server has been selected in deployConfigure()
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployBasicsRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployBasicsRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	org := dctx.Organization

	if len(org.Domains) == 0 {
		return fmt.Errorf("primary domain %q does not exist - create it before deploying any server", org.Origin)
	}

	if ui.Dry() {
		ui.DryShow("deploying basic system settings")
	} else {
		if err := DeployPrepare(ctx, dctx); err != nil {
			return err
		}
	}

	if err := basicsSetup(ctx, dctx); err != nil {
		return err
	}

	if err := basicsSystem(ctx, dctx); err != nil {
		return err
	}

	if err := basicsPackages(ctx, dctx); err != nil {
		return err
	}

	if err := updateFirewall(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func basicsSetup(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying selections and kernel config")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.LibStatePath(),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.LibStatePath(protocol.SelectionsName),
		Content: render.Parse("system/selections", org),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("sysctl.d", "90-gd-tools.conf"),
		Content: render.Parse("system/gd-tools.conf", nil),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

// basicsSystem installs the fundamental system environment for gd-tools.
func basicsSystem(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	if ui.Dry() {
		ui.DryShow("deploying operating system environment")
		return nil
	}

	system := protocol.System{
		Hostname:  srv.FQDN(),
		Timezone:  org.Timezone,
		SwapSize:  srv.SwapSize,
		UbuntuPro: org.UbuntuPro,
		Mounts:    srv.Mounts,
	}

	req := protocol.Request{
		System: &system,
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	if dctx.Breakpoint != "" {
		return fmt.Errorf("%s", dctx.Breakpoint)
	}

	return nil
}

// basicsPackages installs or updates the Debian packages.
func basicsPackages(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying operating system packages")
		return nil
	}

	req.AddRepo("caddy")
	req.AddRepo("docker")

	req.Packages = srv.Baseline.CommonPackages
	req.Upgrade = dctx.Upgrade

	if srv.FQDN() == org.MailFQDN() {
		req.AddRepo("dovecot")
		req.AddRepo("rspamd")
		req.Packages = append(req.Packages, srv.Baseline.MailPackages...)
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	if dctx.Breakpoint != "" {
		return fmt.Errorf("%s", dctx.Breakpoint)
	}

	return nil
}
