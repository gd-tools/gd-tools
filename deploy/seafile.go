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

func DeploySeafileCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <fqdn>",
		Short: "Deploy a Seafile Professional instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return dctx.finishAppDeployment(deploySeafileRun(cmd.Context(), dctx))
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}
	cmd.Flags().BoolVar(&dctx.Pull, FlagPull, false, appPullHelp)
	return cmd
}

func deploySeafileRun(ctx context.Context, dctx *DeployContext) error {
	sea := dctx.Seafile
	if sea.AdminPassword == "" {
		return fmt.Errorf("Seafile %s: missing initial administrator password", sea.FQDN())
	}
	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}
	if ui.Dry() {
		ui.DryShow("deploying Seafile " + sea.FQDN())
		return nil
	}

	fqdn := sea.FQDN()
	publicDNS := publicSiteDNS(dctx.Server, sea.DomainName, fqdn, fqdn)
	opts := dns.OptionsDNS{Provider: sea.Provider, SkipDNS: dctx.SkipDNS, SkipMX: dctx.SkipMX}
	if err := reconcilePublicDNS(ctx, opts, publicDNS...); err != nil {
		return err
	}

	lyt := dctx.Layout
	dir := lyt.DataPath(fqdn)
	req := protocol.Request{Seafile: &protocol.Seafile{
		FQDN: fqdn, Project: sea.Short, Port: sea.Port, Pull: dctx.Pull,
		Admin: sea.Admin, AdminPassword: sea.AdminPassword,
	}}
	req.AddDirectory(protocol.Directory{Path: dir, User: "root", Group: "root", DirMode: 0o755})
	req.AddFile(protocol.File{
		Task: protocol.FileTaskWrite, Path: lyt.DataPath(fqdn, "compose.yaml"),
		Content: render.Parse("seafile/compose.yaml", sea), Mode: 0o600, User: "root", Group: "root",
	})
	req.AddFile(protocol.File{
		Task: protocol.FileTaskWrite, Path: lyt.BinPath(sea.Short),
		Content: render.Parse("docker/short", struct{ Path string }{dir}), Mode: 0o700, User: "root", Group: "root",
	})
	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	dctx.caddyFiles = append(dctx.caddyFiles, protocol.File{
		Task: protocol.FileTaskWrite, Path: lyt.CaddySitePath(fqdn),
		Content: render.Parse("seafile/caddy", sea), PublicDNS: publicDNS,
		Mode: 0o644, User: "root", Group: "root", Service: "caddy",
	})
	if err := restartServices(ctx, dctx); err != nil {
		return err
	}
	verify := &protocol.Seafile{FQDN: fqdn, VerifyHTTPS: true, Libraries: sea.Libraries}
	for _, user := range sea.Users {
		verify.Users = append(verify.Users, protocol.SeafileUser(user))
	}
	for _, group := range sea.Groups {
		verify.Groups = append(verify.Groups, protocol.SeafileGroup(group))
	}
	for _, grant := range sea.Grants {
		verify.Grants = append(verify.Grants, protocol.SeafileGrant{
			Library: grant.Library, Group: grant.Group, Permission: string(grant.Permission),
		})
	}
	if verify.HasResources() {
		verify.Admin, verify.AdminPassword = sea.Admin, sea.AdminPassword
	}
	_, err := Send(ctx, dctx, &protocol.Request{Seafile: verify})
	return err
}
