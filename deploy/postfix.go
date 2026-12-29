package deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	Smtp2goPort = 587
)

const deployPostfixDescribe = `Deploy the Postfix SMTP server

The command configures email domains, mailboxes, aliases and relay settings.`

func DeployPostfixCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "16-postfix",
		Short: "Deploy the Postfix SMTP server",
		Long:  deployPostfixDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployPostfixRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployPostfixRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deploySmtp2goRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := postfixDNS(ctx, dctx); err != nil {
		return err
	}

	if err := postfixVmailUser(ctx, dctx); err != nil {
		return err
	}

	if err := postfixConfig(ctx, dctx); err != nil {
		return err
	}

	if err := postfixDomains(ctx, dctx); err != nil {
		return err
	}

	if err := postfixMailboxes(ctx, dctx); err != nil {
		return err
	}

	if err := postfixAliases(ctx, dctx); err != nil {
		return err
	}

	if err := postfixRelay(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func postfixDNS(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	if dctx.SkipDNS {
		ui.Skip("skipping Postfix DNS")
		return nil
	}
	if ui.Dry() {
		ui.DryShow("deploying Postfix DNS")
		return nil
	}

	for _, dom := range org.Domains {
		// N.B. the records for the Origin domain were set by 03-dns.
		if dom.FQDN() != org.MailFQDN() {
			if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, org.MailHost, srv.FQDN()); err != nil {
				return err
			}
		}

		if dom.Legacy {
			if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, "smtp", srv.FQDN()); err != nil {
				return err
			}
		}

		if dom.Alias != "" {
			if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, dom.Alias, srv.FQDN()); err != nil {
				return err
			}
		}

		if !dctx.SkipMX {
			if err := dns.SetMX(ctx, dom.Provider, dom.DomainName, dom.GetMXs()); err != nil {
				return err
			}
		}

		if err := DeployCertificate(ctx, dctx, "postfix", dom.Provider, dom.MailFQDNs()...); err != nil {
			return err
		}
	}

	return nil
}

func postfixVmailUser(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix vmail user")
		return nil
	}

	req.SystemUser = &protocol.SystemUser{
		Name:    "vmail",
		Comment: "Virtual Mail User",
		System:  true,
		Shell:   "/usr/sbin/nologin",
		HomeDir: lyt.VmailPath(),
	}

	resp, err := Send(ctx, dctx, &req)
	if err != nil {
		return err
	}

	if resp.UserID.Name == "" {
		return fmt.Errorf("failed to create vmail user")
	}

	if srv.VmailUser != resp.UserID {
		srv.VmailUser = resp.UserID
		if err := org.SaveOrganization(); err != nil {
			return err
		}
	}

	return nil
}

func postfixConfig(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix main.cf and master.cf")
		return nil
	}

	if srv.VmailUser.UID == "" || srv.VmailUser.GID == "" {
		return fmt.Errorf("vmail user UID or GID is missing")
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("postfix", "main.cf"),
		Content: render.Parse("postfix/main.cf", srv),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("postfix", "master.cf"),
		Content: render.Parse("postfix/master.cf", srv),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postfixDomains(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix domain files")
		return nil
	}

	req.AddDirectory(protocol.Directory{
		Path:      lyt.MailboxesPath(),
		User:      "vmail",
		Group:     "vmail",
		DirMode:   0o700,
		FileMode:  0o600,
		Recursive: true,
	})

	var domBld protocol.Builder
	var sniBld protocol.Builder

	for index := range org.Domains {
		dom := &org.Domains[index]

		req.AddDirectory(protocol.Directory{
			Path:     lyt.MailboxesPath(dom.DomainName),
			DirMode:  0o700,
			FileMode: 0o600,
			User:     "vmail",
			Group:    "vmail",
		})

		domBld.Addf("%s OK", dom.DomainName)

		for _, fqdn := range dom.MailFQDNs() {
			privKey := lyt.EtcPath("postfix", "tls", fqdn, "privkey.pem")
			pubCert := lyt.EtcPath("postfix", "tls", fqdn, "pubcert.pem")

			sniBld.Addf("%s %s %s", fqdn, privKey, pubCert)
		}
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    lyt.EtcPath("postfix", "virtual_domains"),
		Content: domBld.Bytes(),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("postfix", "sni_maps"),
		Content: sniBld.Bytes(),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postfixMailboxes(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix mailboxes")
		return nil
	}

	var bld protocol.Builder

	for index := range org.Accounts {
		acct := &org.Accounts[index]
		mboxDir := lyt.MailboxesPath(acct.DomainName(), acct.LocalPart())
		req.AddDirectory(protocol.Directory{
			Path:     mboxDir,
			DirMode:  0o700,
			FileMode: 0o600,
			User:     "vmail",
			Group:    "vmail",
		})

		req.AddDirectory(protocol.Directory{
			Path:     filepath.Join(mboxDir, "Maildir"),
			User:     "vmail",
			Group:    "vmail",
			DirMode:  0o700,
			FileMode: 0o600,
		})

		bld.Addf("%s %s/", acct.Email, acct.Email)

		data, err := json.MarshalIndent(acct.Mailbox(), "", "  ")
		if err != nil {
			return err
		}

		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    filepath.Join(mboxDir, "mailbox.json"),
			Content: data,
			Mode:    0o600,
			User:    "vmail",
			Group:   "vmail",
		})
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    lyt.EtcPath("postfix", "virtual_mailboxes"),
		Content: bld.Bytes(),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postfixAliases(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix aliases")
		return nil
	}

	var bld protocol.Builder

	for _, acct := range org.Accounts {
		for _, alias := range strings.Split(acct.Aliases, ",") {
			if alias == "" {
				continue
			}
			bld.Addf("%s@%s %s", alias, acct.DomainName(), acct.Email)
		}
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    lyt.EtcPath("postfix", "virtual_aliases"),
		Content: bld.Bytes(),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

func postfixRelay(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	org := dctx.Organization
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("deploying Postfix SMTP2GO relay")
		return nil
	}

	var bld protocol.Builder

	// Enable SMTP2GO if at least one sender domain requires it.
	useSmtp2go := false
	for _, dom := range org.Domains {
		if dom.Smtp2go {
			useSmtp2go = true
			break
		}
	}

	if useSmtp2go {
		if org.Smtp2goHost == "" || org.Smtp2goUser == "" || org.Smtp2goPswd == "" {
			return fmt.Errorf("incomplete SMTP2GO relay configuration")
		}
		bld.Addf("[%s]:%d %s:%s", org.Smtp2goHost, Smtp2goPort, org.Smtp2goUser, org.Smtp2goPswd)
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    lyt.EtcPath("postfix", "sasl_passwd"),
		Content: bld.Bytes(),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	// Sender-dependent relay selection.
	bld.Reset()

	if useSmtp2go {
		for _, dom := range org.Domains {
			if !dom.Smtp2go {
				continue
			}

			bld.Addf("/@%s$/ [%s]:%d", regexp.QuoteMeta(dom.DomainName), org.Smtp2goHost, Smtp2goPort)
		}
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("postfix", "sender_dependent_relayhost_maps"),
		Content: bld.Bytes(),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	// Require TLS for the SMTP2GO relay.
	bld.Reset()

	if useSmtp2go {
		bld.Addf("[%s]:%d encrypt", org.Smtp2goHost, Smtp2goPort)
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskPostmap,
		Path:    lyt.EtcPath("postfix", "tls_policy"),
		Content: bld.Bytes(),
		Mode:    0o600,
		User:    "root",
		Group:   "root",
		Service: "postfix",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
