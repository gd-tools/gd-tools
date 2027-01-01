package deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDovecotDescribe = `Deploy the Dovecot IMAP server

The command configures IMAP and local mail delivery.`

func DeployDovecotCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "17-dovecot",
		Short: "Deploy the Dovecot IMAP server",
		Long:  deployDovecotDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployDovecotRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployDovecotRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployPostfixRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := dovecotDNS(ctx, dctx); err != nil {
		return err
	}

	if err := dovecotConfig(ctx, dctx); err != nil {
		return err
	}

	if err := dovecotDomains(ctx, dctx); err != nil {
		return err
	}

	/* TODO move to deploy/20-selfcare.go
	if err := dovecotSelfcare(ctx, dctx); err != nil {
		return err
	}
	*/

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func dovecotDNS(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization

	if dctx.SkipDNS {
		ui.Skip("skipping Dovecot DNS")
		return nil
	}
	if ui.Dry() {
		ui.DryShow("deploying Dovecot DNS")
		return nil
	}

	for _, dom := range org.Domains {
		domains := dom.MailFQDNs()

		if err := DeployCertificate(ctx, dctx, "dovecot", dom.Provider, domains...); err != nil {
			return err
		}
	}

	return nil
}

func dovecotConfig(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Dovecot config files")
		return nil
	}

	confFiles := []string{
		"10-auth.conf",
		"10-mail.conf",
		"10-master.conf",
		"10-ssl.conf",
		"20-lmtp.conf",
	}

	req.AddDirectory(protocol.Directory{
		Path:     lyt.VmailPath("dovecot"),
		DirMode:  0o770,
		FileMode: 0o660,
		User:     "www-data",
		Group:    "dovecot",
	})

	for _, confName := range confFiles {
		content := render.Parse("dovecot/"+confName, srv)
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.EtcPath("dovecot", "conf.d", confName),
			Content: content,
			Backup:  true,
			Mode:    0o644,
			User:    "root",
			Group:   "root",
			Service: "dovecot",
		})
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func dovecotDomains(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Dovecot domain files")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:     lyt.VmailPath("dovecot"),
		DirMode:  0o770,
		FileMode: 0o660,
		User:     "www-data",
		Group:    "dovecot",
	})

	for _, dom := range org.Domains {
		favicon := dom.Favicon
		if favicon == "" {
			favicon = org.Favicon
		}
		if favicon != "" {
			data, err := LoadLogo(lyt, favicon, 64)
			if err != nil {
				return fmt.Errorf("load favicon %q: %w", favicon, err)
			}
			req.AddFile(protocol.File{
				Task:    protocol.FileTaskWrite,
				Path:    lyt.MailboxesPath(dom.DomainName, protocol.DomainFaviconName),
				Content: data,
				Mode:    0o600,
				User:    "vmail",
				Group:   "vmail",
			})
		}

		domInfo := protocol.DomainInfo{
			AccountOffset: org.AccountOffset,
			DomainOffset:  org.DomainOffset,
			HasFavicon:    favicon != "",
			Language:      org.Language,
			SelfcareFQDN:  dom.SelfcareFQDN(),
			SelfcarePort:  dom.SelfcarePort(),
			WebmailFQDN:   dom.WebmailFQDN(),
			DisplayName:   dom.DisplayName,
			ImprintURL:    dom.ImprintURL,
			PrivacyURL:    dom.PrivacyURL,
		}
		domData, err := json.MarshalIndent(domInfo, "", "  ")
		if err != nil {
			return err
		}
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.MailboxesPath(dom.DomainName, protocol.DomainInfoName),
			Content: domData,
			Mode:    0o600,
			User:    "vmail",
			Group:   "vmail",
			Service: "gd-mail-" + dom.DomainName,
		})

		if dom.LogoFile != "" {
			logoData, err := LoadLogo(lyt, dom.LogoFile, 512)
			if err != nil {
				return err
			}
			req.AddFile(protocol.File{
				Task:    protocol.FileTaskWrite,
				Path:    lyt.MailboxesPath(dom.DomainName, protocol.DomainLogoName),
				Content: logoData,
				Mode:    0o600,
				User:    "vmail",
				Group:   "vmail",
			})
		}
	}

	for _, acct := range org.Accounts {
		dom := acct.Domain
		cred := protocol.Credential{
			Email: acct.Email,
			Value: acct.InitArgon,
		}
		req.Credentials = append(req.Credentials, cred)

		mboxPath := lyt.MailboxesPath(dom.DomainName, acct.LocalPart())

		req.AddDirectory(protocol.Directory{
			Path:     filepath.Join(mboxPath, "sieve"),
			DirMode:  0o700,
			FileMode: 0o600,
			User:     "vmail",
			Group:    "vmail",
		})

		spamContent := render.Parse("dovecot/spam.sieve", dom)
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    filepath.Join(mboxPath, "sieve", "spam.sieve"),
			Content: spamContent,
			Mode:    0o600,
			User:    "vmail",
			Group:   "vmail",
			Service: "dovecot",
		})

		mainContent := render.Parse("dovecot/main.sieve", dom)
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    filepath.Join(mboxPath, "sieve", "main.sieve"),
			Content: mainContent,
			Mode:    0o600,
			User:    "vmail",
			Group:   "vmail",
			Service: "dovecot",
		})

		req.AddFile(protocol.File{
			Task:   protocol.FileTaskSymlink,
			Path:   filepath.Join(mboxPath, ".dovecot.sieve"),
			Target: filepath.Join(mboxPath, "sieve", "main.sieve"),
			User:   "vmail",
			Group:  "vmail",
		})
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

// TODO move to deploy/20-selfcare.go
func dovecotSelfcare(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Dovecot selfcare files")
		return nil
	}

	// The writable directory must exist before systemd starts Selfcare.
	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath("rspamd"),
		DirMode: 0o755,
		User:    "root",
		Group:   "root",
	})

	for _, dom := range dctx.Organization.Domains {
		vars := struct {
			Path   string
			Domain string
			Vmail  string
			Rspamd string
		}{
			Path:   lyt.BootstrapBinary(),
			Domain: dom.DomainName,
			Vmail:  lyt.VmailPath(),
			Rspamd: lyt.DataPath("rspamd"),
		}

		name := "gd-mail-" + dom.DomainName + ".service"
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskService,
			Path:    lyt.ServicePath(name),
			Content: render.Parse("system/gd-mail.service", vars),
			Mode:    0o644,
			User:    "root",
			Group:   "root",
			Service: "gd-mail-" + dom.DomainName,
		})

		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    lyt.CaddySitesPath(dom.SelfcareFQDN()) + ".caddy",
			Content: render.Parse("selfcare/caddy", dom),
			Mode:    0o640,
			User:    "root",
			Group:   "caddy",
			Service: "caddy",
		})
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
