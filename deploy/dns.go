package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDNSDescribe = `Synchronize DNS records with the configured provider

The command ensures valid CAA records and creates the A/AAAA records for the current server.`

func DeployDNSCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "03-dns",
		Short: "Deploy CAA and A/AAAA records for the server",
		Long:  deployDNSDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deployDNSRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployDNSRun(ctx context.Context, dctx *DeployContext, _ bool) error {
	srv := dctx.Server

	if err := deployDirectoriesRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying DNS")
		return nil
	}

	if dctx.SkipDNS {
		ui.Action("skipping DNS for server Caddy deployment")
		return nil
	}

	if err := dns.SetCAA(ctx, srv.Provider, srv.DomainName, srv.CAA); err != nil {
		return err
	}

	if err := dns.SetA(ctx, srv.Provider, srv.DomainName, srv.HostName, srv.IPv4Addr); err != nil {
		return err
	}

	if err := dns.SetAAAA(ctx, srv.Provider, srv.DomainName, srv.HostName, srv.IPv6Addr); err != nil {
		return err
	}

	return nil
}

func dnsMailServer(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization

	var smtp2goRecords []dns.Smtp2goCNAMEs

	for _, dom := range org.Domains {
		if dom.Smtp2go && !dctx.SkipSmtp2go {
			records, err := dns.PrepareSmtp2go(ctx, dom.Provider, dom.DomainName)
			if err != nil {
				return err
			}
			smtp2goRecords = append(smtp2goRecords, records)
		}
	}

	/* TODO
	   if len(smtp2goRecords) != 0 {
	           if err := org.ValidateSmtp2goDNSClaims(smtp2goRecords); err != nil {
	                   return err
	           }
	   }
	   for _, records := range smtp2goRecords {
	           if err := records.Apply(ctx); err != nil {
	                   return err
	           }
	   }
	*/

	return nil
}

func VerifyServerPTR(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	fqdn := srv.FQDN()

	// Verify server identity before changing forward DNS.
	if err := dns.VerifyPTR(srv.IPv4Addr, fqdn); err != nil {
		return err
	}
	ui.Debug("PTR %s -> %s", srv.IPv4Addr, fqdn)

	if err := dns.VerifyPTR(srv.IPv6Addr, fqdn); err != nil {
		return err
	}
	ui.Debug("PTR %s -> %s", srv.IPv6Addr, fqdn)

	return nil
}
