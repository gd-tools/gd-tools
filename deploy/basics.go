package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployBasicsDescribe = `Apply basic operating-system settings on the current server.

The command prepares the deployment agent first.`

func DeployBasicsCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "01-basics",
		Short: "Deploy basic system settings",
		Long:  deployBasicsDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployBasicsRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployBasicsRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployPrepareRun(ctx, dctx); err != nil {
		return err
	}

	org := dctx.Organization
	if len(org.Domains) == 0 {
		return fmt.Errorf("primary domain %q does not exist - create it before deploying any server", org.Origin)
	}

	if ui.Dry() {
		ui.DryShow("deploying basic system settings")
		return nil
	}

	if err := basicsSetup(ctx, dctx); err != nil {
		return err
	}

	if err := basicsSystem(ctx, dctx); err != nil {
		return err
	}

	// Hold activation before the following prerequisites write Caddy and mail configuration.
	if dctx.mailConfiguring {
		if _, err := Send(ctx, dctx, &protocol.Request{MailDeployment: protocol.MailDeploymentBegin}); err != nil {
			return err
		}
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
		if err := updateFirewall(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func basicsSetup(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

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

	req.AddDirectory(protocol.Directory{
		Path:    lyt.LibStatePath("ldap"),
		DirMode: 0o700,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.LibStatePath("ldap", "structure.ldif"),
		Content: render.Parse("ldap/structure.ldif", org),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.LibStatePath("ldap", "argon2.ldif"),
		Content: render.Parse("ldap/argon2.ldif", org),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.LibStatePath("ldap", "password"),
		Content: []byte(org.AppPassword),
		Mode:    0o600,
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

	system := protocol.System{
		Hostname:  srv.FQDN(),
		Timezone:  org.Timezone,
		SwapSize:  srv.SwapSize,
		Packages:  srv.Baseline.CommonPackages,
		Upgrade:   dctx.Upgrade,
		UbuntuPro: org.UbuntuPro,
		Mounts:    srv.Mounts,
	}

	fillRepo(&system, "caddy")
	fillRepo(&system, "docker")

	if srv.FQDN() == org.MailFQDN() {
		fillRepo(&system, "dovecot")
		fillRepo(&system, "rspamd")
		system.Packages = append(system.Packages, srv.Baseline.MailPackages...)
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

// fillRepos turns a repo name into key and source.
func fillRepo(system *protocol.System, name string) {
	keyPath := fmt.Sprintf("apt/keys/%s.asc", name)
	key := render.Parse(keyPath, nil)

	srcPath := fmt.Sprintf("apt/sources.d/%s.sources", name)
	src := render.Parse(srcPath, nil)

	repo := protocol.Repo{
		Name:   name,
		Key:    key,
		Source: string(src),
	}

	prefs, err := render.TryLoad("apt/preferences.d/" + name)
	if err == nil {
		repo.Prefs = string(prefs)
	}

	system.Repos = append(system.Repos, repo)
}
