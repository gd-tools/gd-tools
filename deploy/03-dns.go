package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDNSDescribe = `Synchronize DNS records with the configured provider

Use --server to select the server. Default is env(GDT_SERVER).
The command ensures valid CAA records and creates the A/AAAA records for the current server.`

func DeployDNSCmd(dctx *DeployContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "03-dns",
		Short: "`Synchronize DNS records with the configured provider",
		Long:  deployDNSDescribe,
		Args:  cobra.NoArgs,
		// the server has been selected in deployConfigure()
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

	if dctx.SkipDNS {
		ui.Skip("skipping DNS for Caddy deployment")
		return nil
	}
	if ui.Dry() {
		ui.DryShow("synchronizing CAA and A/AAAA DNS records")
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

// VerifyServerPTR ensures identity and authority to proceed with deployment.
func VerifyServerPTR(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	fqdn := srv.FQDN()

	if ui.Dry() {
		ui.DryShow("assume PTR records are valid")
		return nil
	}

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
