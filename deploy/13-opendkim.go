package deploy

import (
	"context"
	"fmt"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployOpenDKIMDescribe = `Deploy DKIM signing on the organization's mail server

The command configures OpenDKIM for the organization's email domains.`

func DeployOpenDKIMCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "13-opendkim",
		Short: "Deploy DKIM signing",
		Long:  deployOpenDKIMDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployOpenDKIMRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployOpenDKIMRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployDiscoveryRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying OpenDKIM")
		return nil
	}

	if err := openDKIMDNS(ctx, dctx); err != nil {
		return err
	}

	if err := openDKIMFiles(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func openDKIMDNS(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	if dctx.SkipDNS {
		ui.Action("skipping DNS for OpenDKIM deployment")
		return nil
	}

	for _, dom := range org.Domains {
		if err := dns.SetDMARC(ctx, dom.Provider, dom.DomainName, dom.DMARC); err != nil {
			return err
		}

		for _, dkim := range dom.DKIMs {
			if dkim.CNAME != "" {
				cname := dkim.Selector + "._domainkey"
				if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, cname, dkim.CNAME); err != nil {
					return err
				}
			} else {
				if err := dns.SetDKIM(ctx, dom.Provider, dom.DomainName, dkim.Selector, dkim.PubValue); err != nil {
					return err
				}
			}
		}

		if !dctx.SkipMX {
			if err := dns.SetSPF(ctx, dom.Provider, dom.DomainName, "@", dom.GetSPF()); err != nil {
				return err
			}
			if dom.DomainName == srv.DomainName {
				if err := dns.SetSPF(ctx, dom.Provider, dom.DomainName, dom.SelfcareHost(), dom.GetSPF()); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func openDKIMFiles(ctx context.Context, dctx *DeployContext) error {
	lyt := dctx.Layout
	srv := dctx.Server
	req := protocol.Request{}

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath("opendkim"),
		DirMode: 0o750,
		User:    "root",
		Group:   "opendkim",
	})

	req.AddDirectory(protocol.Directory{
		Path:    lyt.DataPath("opendkim", "keys"),
		DirMode: 0o750,
		User:    "root",
		Group:   "opendkim",
	})

	var keyBld protocol.Builder
	var signingBld protocol.Builder

	for _, dom := range dctx.Organization.Domains {
		selector, privKey, err := dom.GetLocalDKIM()
		if err != nil {
			return err
		}

		req.AddDirectory(protocol.Directory{
			Path:    lyt.DataPath("opendkim", "keys", dom.DomainName),
			DirMode: 0o750,
			User:    "root",
			Group:   "opendkim",
		})

		privKeyPath := lyt.DataPath("opendkim", "keys", dom.DomainName, selector+".private")
		req.AddFile(protocol.File{
			Task:    protocol.FileTaskWrite,
			Path:    privKeyPath,
			Content: privKey,
			Mode:    0o640,
			User:    "root",
			Group:   "opendkim",
			Service: "opendkim",
		})

		keyLine := fmt.Sprintf("%s._domainkey.%s %s:%s:%s",
			selector, dom.DomainName,
			dom.DomainName, selector, privKeyPath,
		)
		keyBld.Add(keyLine)

		signingLine := fmt.Sprintf("*@%s %s._domainkey.%s",
			dom.DomainName, selector, dom.DomainName,
		)
		signingBld.Add(signingLine)
	}

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "KeyTable"),
		Content: keyBld.Bytes(),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "SigningTable"),
		Content: signingBld.Bytes(),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim", "TrustedHosts"),
		Content: render.Parse("opendkim/trusted.hosts", srv),
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	req.AddFile(protocol.File{
		Task:    protocol.FileTaskWrite,
		Path:    lyt.EtcPath("opendkim.conf"),
		Content: render.Parse("opendkim/opendkim.conf", srv),
		Backup:  true,
		Mode:    0o644,
		User:    "root",
		Group:   "root",
		Service: "opendkim",
	})

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
