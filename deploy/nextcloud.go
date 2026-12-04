package deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployNextcloudDescribe = `Deploy a Nextcloud instance on its hosting server.

Provide the instance FQDN.
The command starts the stack, reconciles Nextcloud and its resources, then
activates Caddy after local readiness succeeds.
Use --pull to refresh the configured image tags before starting the stack.`

func DeployNextcloudCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <fqdn>",
		Short: "Deploy a Nextcloud instance",
		Long:  deployNextcloudDescribe,
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			return dctx.finishAppDeployment(deployNextcloudRun(cmd.Context(), dctx))
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

	flags := cmd.Flags()
	flags.BoolVar(&dctx.Pull, FlagPull, false, appPullHelp)
	return cmd
}

func deployNextcloudRun(ctx context.Context, dctx *DeployContext) error {
	if err := deployLDAPRun(ctx, dctx, false); err != nil {
		return err
	}
	if ui.Dry() {
		ui.DryShow("deploying Nextcloud " + dctx.Nextcloud.FQDN())
		return nil
	}

	if err := nextcloudDNS(ctx, dctx); err != nil {
		return err
	}
	cfg, err := nextcloudSettings(dctx)
	if err != nil {
		return err
	}
	if err := nextcloudFiles(ctx, dctx); err != nil {
		return err
	}
	if err := nextcloudStart(ctx, dctx); err != nil {
		return fmt.Errorf("start Nextcloud containers: %w", err)
	}
	if err := nextcloudResources(ctx, dctx, cfg); err != nil {
		return err
	}
	nextcloudCaddy(dctx)

	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func nextcloudDNS(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	nxt := dctx.Nextcloud

	opts := dns.OptionsDNS{
		Provider: nxt.Provider,
		SkipDNS:  dctx.SkipDNS,
		SkipMX:   dctx.SkipMX,
	}

	if err := reconcilePublicDNS(ctx, opts, publicHost(srv, nxt.DomainName, nxt.FQDN())); err != nil {
		return err
	}

	return nil
}

func nextcloudFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	nxt := dctx.Nextcloud
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath(nxt.FQDN()),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	for _, name := range []string{"install.php", "occ.php", "ready.php", "www-data"} {
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.DataPath(nxt.FQDN(), name),
			Content: render.Parse("nextcloud/"+name, nxt),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
	}

	adminPassword, err := nxt.AdminPswd()
	if err != nil {
		return err
	}
	quoteCompose := func(password string) string {
		encoded, _ := json.Marshal(password)
		return strings.ReplaceAll(string(encoded), "$", "$$")
	}
	compose := struct {
		*resource.Nextcloud
		ComposeDBPassword, ComposeAdminPassword string
	}{nxt, quoteCompose(nxt.Password), quoteCompose(adminPassword)}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DataPath(nxt.FQDN(), "compose.yaml"),
		Content: render.Parse("nextcloud/compose.yaml", compose),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	data := struct {
		Path string
	}{
		Path: lyt.DataPath(nxt.FQDN()),
	}
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.BinPath(nxt.Short),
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

func nextcloudStart(ctx context.Context, dctx *DeployContext) error {
	nxt := dctx.Nextcloud
	req := protocol.Request{Compose: &protocol.Compose{
		Path:    dctx.Layout.DataPath(nxt.FQDN()),
		FQDN:    nxt.FQDN(),
		Project: nxt.Short,
		Pull:    dctx.Pull,
	}}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func nextcloudCaddy(dctx *DeployContext) {
	lyt := dctx.Layout
	nxt := dctx.Nextcloud

	dctx.caddyFiles = append(dctx.caddyFiles, protocol.File{
		Task:      protocol.FileTaskWrite,
		Path:      lyt.CaddySitePath(nxt.FQDN()),
		Content:   render.Parse("nextcloud/caddy", nxt),
		PublicDNS: []protocol.PublicDNS{publicHost(dctx.Server, nxt.DomainName, nxt.FQDN())},
		Mode:      0o644,
		User:      "root",
		Group:     "root",
		Service:   "caddy",
	})
}

func nextcloudSettings(dctx *DeployContext) (protocol.NextcloudSettings, error) {
	nxt := dctx.Nextcloud
	adminName, err := nxt.AdminName()
	if err != nil {
		return protocol.NextcloudSettings{}, err
	}
	adminEmail, err := nxt.AdminEmail()
	if err != nil {
		return protocol.NextcloudSettings{}, err
	}
	mailLocal, err := nxt.MailFrom("local")
	if err != nil {
		return protocol.NextcloudSettings{}, err
	}
	mailDomain, err := nxt.MailFrom("domain")
	if err != nil {
		return protocol.NextcloudSettings{}, err
	}
	return protocol.NextcloudSettings{
		InstanceID: nxt.Instance, Salt: nxt.Salt, Secret: nxt.Secret,
		Admin: nxt.Admin, AdminName: adminName, AdminEmail: adminEmail,
		LDAPBase: dctx.Organization.BaseDN(), LDAPPassword: dctx.Organization.AppPassword,
		TrustedProxy: nxt.Server.DockerGateway(nxt.Port), URL: "https://" + nxt.FQDN() + nxt.SlashSubDir(),
		SubDir: nxt.SlashSubDir(), Region: dctx.Organization.Region, Language: dctx.Organization.Language,
		MailHost: dctx.Organization.MailFQDN(), MailUser: dctx.Organization.RelayEmail(),
		MailPassword: dctx.Organization.RelayPswd, MailLocal: mailLocal, MailDomain: mailDomain,
	}, nil
}

func nextcloudResources(ctx context.Context, dctx *DeployContext, cfg protocol.NextcloudSettings) error {
	nxt := dctx.Nextcloud
	req := protocol.Request{}

	req.Nextcloud = &protocol.Nextcloud{
		FQDN:     nxt.FQDN(),
		Settings: &cfg,

		Apps:    nxt.Apps,
		Folders: nxt.Folders,
		Grants:  nxt.Grants,
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
