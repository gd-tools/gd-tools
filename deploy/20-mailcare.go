package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployMailcareDescribe = `Deploy mailcare self-care

The command configures mailcare for a given or all email domains.`

func DeployMailcareCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "20-mailcare [domain]",
		Short: "Deploy mailcare self-care",
		Long:  deployMailcareDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployMailcareRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	return cmd
}

func deployMailcareRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	org := dctx.Organization

	if err := deployWebmailRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := mailcareUser(ctx, dctx); err != nil {
		return err
	}

	if dctx.Domain != nil {
		dom := dctx.Domain
		if err := mailcareDomain(ctx, dctx, dom); err != nil {
			return err
		}
		dctx.Domain = dom
	} else {
		for index := range org.Domains {
			dom := &org.Domains[index]
			if err := mailcareDomain(ctx, dctx, dom); err != nil {
				return err
			}
		}
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func mailcareUser(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying mailcare user")
		return nil
	}

	req.SystemUser = &protocol.SystemUser{
		Name:    "mailcare",
		Comment: "mail self-care User",
		System:  true,
		Shell:   "/usr/sbin/nologin",
		HomeDir: lyt.VmailPath(),
	}

	resp, err := Send(ctx, dctx, &req)
	if err != nil {
		return err
	}

	if resp.UserID.Name == "" {
		return fmt.Errorf("failed to create mailcare user")
	}

	if srv.MailcareUser != resp.UserID {
		srv.MailcareUser = resp.UserID
		if err := org.SaveOrganization(); err != nil {
			return err
		}
	}

	return nil
}

func mailcareDomain(ctx context.Context, dctx *DeployContext, dom *resource.Domain) error {
	dctx.Domain = dom
	defer func() {
		dctx.Domain = nil
	}()

	if err := mailcareDomainFiles(ctx, dctx); err != nil {
		return err
	}

	if err := mailcareDomainCompose(ctx, dctx); err != nil {
		return err
	}

	if err := mailcareDomainCaddy(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func mailcareDomainFiles(ctx context.Context, dctx *DeployContext) error {
	// lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying mailcare files for " + dom.DomainName)
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    dom.MailcarePath(),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	/* TODO enable step-by-step
	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    dom.MailcarePath(".env"),
		Content: render.Parse("mailcare/dot.env", dom),
		Mode:    0o600,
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
			Path:    dom.MailcarePath("logo.png"),
			Content: logoData,
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.MailcarePath("branding.php"),
			Content: render.Parse("mailcare/branding.php", dom),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
	}
	*/

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func mailcareDomainCompose(ctx context.Context, dctx *DeployContext) error {
	/* TODO enable step-by-step
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Docker for " + dom.DomainName)
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskCompose,
		Path:    dom.MailcarePath("compose.yaml"),
		Content: render.Parse("mailcare/compose.yaml", dom),
		Pull:    dctx.Upgrade,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
	})

	// N.B. The data directory will be created by the docker compose command

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}
	*/

	return nil
}

func mailcareDomainCaddy(ctx context.Context, dctx *DeployContext) error {
	/* TODO enable step-by-step
	lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Caddy for " + dom.DomainName)
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(dom.MailcareFQDN() + ".caddy"),
		Content: render.Parse("mailcare/caddy", dom),
		Mode:    0o640,
		User:    "root",
		Group:   "caddy",
		Service: "caddy",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}
	*/

	return nil
}
