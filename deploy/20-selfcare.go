package deploy

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

//go:embed artifacts/gd-selfcare-linux-amd64
var embeddedSelfcare []byte

const deploySelfcareDescribe = `Deploy email selfcare

The command configures selfcare for a given or all email domains.`

func DeploySelfcareCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "20-selfcare [domain]",
		Short: "Deploy email selfcare",
		Long:  deploySelfcareDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deploySelfcareRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	return cmd
}

func deploySelfcareRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	// org := dctx.Organization

	if err := deployWebmailRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := selfcareUser(ctx, dctx); err != nil {
		return err
	}

	if err := selfcareBinary(ctx, dctx); err != nil {
		return err
	}

	/* TODO enable step-by-step
	if dctx.Domain != nil {
		dom := dctx.Domain
		if err := selfcareDomain(ctx, dctx, dom); err != nil {
			return err
		}
		dctx.Domain = dom
	} else {
		for index := range org.Domains {
			dom := &org.Domains[index]
			if err := selfcareDomain(ctx, dctx, dom); err != nil {
				return err
			}
		}
	}
	*/

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func selfcareUser(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying selfcare user")
		return nil
	}

	req.SystemUser = &protocol.SystemUser{
		Name:    "selfcare",
		Comment: "email selfcare User",
		System:  true,
		Shell:   "/usr/sbin/nologin",
		HomeDir: lyt.VmailPath(),
	}

	resp, err := Send(ctx, dctx, &req)
	if err != nil {
		return err
	}

	if resp.UserID.Name == "" {
		return fmt.Errorf("failed to create selfcare user")
	}

	if srv.SelfcareUser != resp.UserID {
		srv.SelfcareUser = resp.UserID
		if err := org.SaveOrganization(); err != nil {
			return err
		}
	}

	return nil
}

func selfcareBinary(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("transferring selfcare binary")
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.DownloadsPath("gd-selfcare"),
		Content: embeddedSelfcare,
		Mode:    0o755,
		User:    "root",
		Group:   "root",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func selfcareDomain(ctx context.Context, dctx *DeployContext, dom *resource.Domain) error {
	dctx.Domain = dom
	defer func() {
		dctx.Domain = nil
	}()

	// selfcareDNS has been handled by 17-dovecot.

	if err := selfcareFiles(ctx, dctx); err != nil {
		return err
	}

	if err := selfcareCompose(ctx, dctx); err != nil {
		return err
	}

	if err := selfcareCaddy(ctx, dctx); err != nil {
		return err
	}

	return nil
}

func selfcareFiles(ctx context.Context, dctx *DeployContext) error {
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying selfcare files for " + dom.DomainName)
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:    dom.SelfcarePath(),
		User:    "root",
		Group:   "root",
		DirMode: 0o755,
	})

	req.AddDirectory(protocol.Directory{
		Path:    dom.SelfcarePath("api"),
		User:    "root",
		Group:   "selfcare",
		DirMode: 0o750,
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    dom.SelfcarePath(".env"),
		Content: render.Parse("selfcare/dot.env", dom),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
	})

	/* TODO enable step-by-step
	if dom.LogoFile != "" {
		logoData, err := LoadLogo(lyt, dom.LogoFile, 512)
		if err != nil {
			return err
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.SelfcarePath("logo.png"),
			Content: logoData,
			Mode:    0o644,
			User:    "root",
			Group:   "root",
		})
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    dom.SelfcarePath("branding.php"),
			Content: render.Parse("selfcare/branding.php", dom),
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

func selfcareCompose(ctx context.Context, dctx *DeployContext) error {
	/* TODO enable step-by-step
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Docker for " + dom.DomainName)
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskCompose,
		Path:    dom.SelfcarePath("compose.yaml"),
		Content: render.Parse("selfcare/compose.yaml", dom),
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

func selfcareCaddy(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	dom := dctx.Domain
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Caddy for " + dom.DomainName)
		return nil
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.CaddySitesPath(dom.SelfcareFQDN() + ".caddy"),
		Content: render.Parse("selfcare/caddy", dom),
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
