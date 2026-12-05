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

const deployOwnCloudDescribe = `Deploy an ownCloud instance.

Provide the instance FQDN. Without flags, configure DNS, write the Docker Compose configuration, start
the ownCloud stack and configure Caddy.

Use --1-files to stop after generating the deployment files.
Use --2-stack to stop after starting the stack.
Use --3-caddy to apply the deployment through Caddy configuration.`

var (
	ownFlagFiles bool
	ownFlagStack bool
)

func DeployOwnCloudCmd(dctx *DeployContext) *cobra.Command {
	owncloudCmd := &cobra.Command{
		Use:   "owncloud <fqdn>",
		Short: "Deploy an ownCloud instance",
		Long:  deployOwnCloudDescribe,
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			return dctx.finishAppDeployment(deployOwnCloudRun(cmd.Context(), dctx))
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	if org := resource.GetCurrentOrganization(); org != nil {
		owncloudCmd.ValidArgsFunction = org.CompleteOwnClouds
	}

	flags := owncloudCmd.Flags()
	flags.BoolVar(&dctx.Pull, FlagPull, false, appPullHelp)
	flags.BoolVar(&ownFlagFiles, "1-files", false, "stop after DNS configuration and file generation")
	owncloudCmd.MarkFlagsMutuallyExclusive(FlagPull, "1-files")
	flags.BoolVar(&ownFlagStack, "2-stack", false, "start the complete ownCloud stack, but not yet Caddy")
	flags.Bool("3-caddy", false, "apply the deployment through Caddy configuration")

	return owncloudCmd
}

func deployOwnCloudRun(ctx context.Context, dctx *DeployContext) error {
	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}
	if ui.Dry() {
		ui.DryShow("deploying ownCloud " + dctx.OwnCloud.FQDN())
		return nil
	}

	if err := owncloudDNS(ctx, dctx); err != nil {
		return err
	}
	if err := owncloudFiles(ctx, dctx); err != nil {
		return err
	}
	if ownFlagFiles {
		return nil
	}

	if err := owncloudStart(ctx, dctx); err != nil {
		return fmt.Errorf("Start containers: %w", err)
	}
	if ownFlagStack {
		return nil
	}

	owncloudCaddy(dctx)

	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func owncloudDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	ocl := dctx.OwnCloud

	opts := dns.OptionsDNS{
		Provider: ocl.Provider,
		SkipDNS:  dctx.SkipDNS,
		SkipMX:   dctx.SkipMX,
	}

	if err := reconcilePublicDNS(ctx, opts, publicHost(srv, ocl.DomainName, ocl.FQDN())); err != nil {
		return err
	}

	return nil
}

func owncloudFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	ocl := dctx.OwnCloud
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(ocl.FQDN()),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	// N.B. When upgrading, the numeric uid/gid must be checked!
	for _, name := range []string{"config", "data"} {
		req.AddDirectory(protocol.Directory{
			Path:    lyt.DataPath(ocl.FQDN(), name),
			User:    "1000",
			Group:   "1000",
			DirMode: 0o750,
		})
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(ocl.FQDN(), "compose.yaml"),
		Content: render.Parse("owncloud/compose.yaml", ocl),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	data := struct {
		Path string
	}{
		Path: lyt.DataPath(ocl.FQDN()),
	}
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.BinPath(ocl.Short),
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

func owncloudStart(ctx context.Context, dctx *DeployContext) error {
	req := protocol.Request{
		Compose: &protocol.Compose{
			Path:    dctx.Layout.DataPath(dctx.OwnCloud.FQDN()),
			FQDN:    dctx.OwnCloud.FQDN(),
			Project: dctx.OwnCloud.Short,
			Pull:    dctx.Pull,
		},
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func owncloudCaddy(dctx *DeployContext) {
	lyt := dctx.Layout
	ocl := dctx.OwnCloud

	dctx.caddyFiles = append(dctx.caddyFiles, protocol.File{
		Task:      protocol.FileTaskWrite,
		Path:      lyt.CaddySitePath(ocl.FQDN()),
		Content:   render.Parse("owncloud/caddy", ocl),
		PublicDNS: []protocol.PublicDNS{publicHost(dctx.Server, ocl.DomainName, ocl.FQDN())},
		Mode:      0o644,
		User:      "root",
		Group:     "root",
		Service:   "caddy",
	})
}
