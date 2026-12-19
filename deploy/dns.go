package deploy

import (
	"context"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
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
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployDNSRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func deployDNSRun(ctx context.Context, dctx *DeployContext, _ bool) error {
	if err := deployDirectoriesRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying DNS")
		return nil
	}

	if dctx.SkipDNS {
		ui.Action("skipping DNS")
		return nil
	}

	ui.Verified("starting DNS deployment")

	srv := dctx.Server
	opts := dns.OptionsDNS{
		Provider: srv.Provider,
		SkipDNS:  dctx.SkipDNS,
		SkipMX:   dctx.SkipMX,
	}

	if err := dns.SetCAA(ctx, opts, srv.DomainName, srv.CAA); err != nil {
		return err
	}

	if err := dns.SetA(ctx, opts, srv.DomainName, srv.HostName, srv.IPv4Addr); err != nil {
		return err
	}

	if err := dns.SetAAAA(ctx, opts, srv.DomainName, srv.HostName, srv.IPv6Addr); err != nil {
		return err
	}

	ui.Verified("completed DNS deployment")

	return nil
}

func dnsMailServer(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	var smtp2goRecords []dns.Smtp2goCNAMEs

	for _, dom := range org.Domains {
		opts := dns.OptionsDNS{
			Provider: dom.Provider,
			SkipDNS:  dctx.SkipDNS,
			SkipMX:   dctx.SkipMX,
		}

		hosts := append([]string{dom.MailHost()}, dom.AliasHosts()...)

		for _, host := range hosts {
			if host == "@" || protocol.MakeFQDN(host, dom.DomName) == srv.FQDN() {
				if err := dns.SetA(ctx, opts, dom.DomName, host, srv.IPv4Addr); err != nil {
					return err
				}
				if err := dns.SetAAAA(ctx, opts, dom.DomName, host, srv.IPv6Addr); err != nil {
					return err
				}
			} else {
				if err := dns.SetCNAME(ctx, opts, dom.DomName, host, srv.FQDN()); err != nil {
					return err
				}
			}
		}

		if err := dns.SetDMARC(ctx, opts, dom.DomName, dom.DMARC); err != nil {
			return err
		}

		for _, dkim := range dom.DKIMs {
			if dkim.CNAME != "" {
				cname := dkim.Selector + "._domainkey"
				if err := dns.SetCNAME(ctx, opts, dom.DomName, cname, dkim.CNAME); err != nil {
					return err
				}
			} else {
				if err := dns.SetDKIM(ctx, opts, dom.DomName, dkim.Selector, dkim.PubValue); err != nil {
					return err
				}
			}
		}

		if err := dns.SetCAA(ctx, opts, dom.DomName, dom.CAA); err != nil {
			return err
		}

		if err := dns.SetMX(ctx, opts, dom.DomName, dom.GetMXs()); err != nil {
			return err
		}

		if err := dns.SetSPF(ctx, opts, dom.DomName, "@", dom.GetSPF()); err != nil {
			return err
		}
		if dom.DomName == srv.DomainName {
			if err := dns.SetSPF(ctx, opts, dom.DomName, dom.MailHost(), dom.GetSPF()); err != nil {
				return err
			}
		}

		if err := dns.SetSTS(ctx, opts, dom.DomName); err != nil {
			return err
		}

		if dom.Smtp2go && !dctx.SkipSmtp2go {
			records, err := dns.PrepareSmtp2go(ctx, opts, dom.DomName)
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

func dnsAppsServer(ctx context.Context, dctx *DeployContext) error {
	ui.Action("DNS for pure apps server")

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

	/* TODO remove
	opts := dns.OptionsDNS{
		Provider: srv.Provider,
		SkipDNS:  dctx.SkipDNS,
		SkipMX:   dctx.SkipMX,
	}

	if err := dns.SetA(ctx, opts, srv.DomainName, srv.HostName, srv.IPv4Addr); err != nil {
		return err
	}

	if err := dns.SetAAAA(ctx, opts, srv.DomainName, srv.HostName, srv.IPv6Addr); err != nil {
		return err
	}
	*/

	return nil
}
