package deploy

import (
	"context"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployDNSDescribe = `Synchronize DNS records with the configured providers.

The command prepares the current server and applies the applicable host and mail records.`

func DeployDNSCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "03-dns",
		Short: "Deploy DNS records to providers",
		Long:  deployDNSDescribe,
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			return deployDNSRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployDNSRun(ctx context.Context, dctx *DeployContext, finish bool) error {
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

	if dctx.IsMailServer() {
		if err := dnsMailServer(ctx, dctx); err != nil {
			return err
		}
	} else {
		if err := dnsAppsServer(ctx, dctx); err != nil {
			return err
		}
	}

	ui.Verified("completed DNS deployment")

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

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

		if err := reconcilePublicDNS(ctx, opts, publicHost(srv, dom.DomName, dom.FQDN())); err != nil {
			return err
		}
		if err := reconcilePublicDNS(ctx, opts, publicAliases(srv, dom.DomName, dom.AliasFQDNs())...); err != nil {
			return err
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

func EnsureServerDNS(ctx context.Context, dctx *DeployContext) error {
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

	// PTRs match. It is now safe to create/update forward DNS.
	opts := dns.OptionsDNS{
		Provider: srv.Provider,
		SkipDNS:  dctx.SkipDNS,
	}

	return reconcilePublicDNS(ctx, opts, publicHost(srv, srv.DomainName, fqdn))
}

func publicHost(srv *resource.Server, zone, name string) protocol.PublicDNS {
	record := protocol.PublicDNS{Name: name, Zone: zone, IPv4: srv.IPv4Addr, IPv6: srv.IPv6Addr}
	if name != srv.FQDN() {
		record.Target = srv.FQDN()
		record.TargetZone = srv.DomainName
	}
	return record
}

func publicAliases(srv *resource.Server, zone string, names []string) []protocol.PublicDNS {
	records := make([]protocol.PublicDNS, 0, len(names))
	for _, name := range names {
		records = append(records, publicHost(srv, zone, name))
	}
	return records
}

func publicSiteDNS(srv *resource.Server, zone, name, canonical string) []protocol.PublicDNS {
	records := []protocol.PublicDNS{publicHost(srv, zone, name)}
	if canonical != name {
		records = append(records, protocol.PublicDNS{Name: canonical, Zone: zone, IPv4: srv.IPv4Addr, IPv6: srv.IPv6Addr})
	}
	return records
}

func reconcilePublicDNS(ctx context.Context, opts dns.OptionsDNS, records ...protocol.PublicDNS) error {
	for _, record := range records {
		label := "@"
		if record.Name != record.Zone {
			label = strings.TrimSuffix(record.Name, "."+record.Zone)
		}
		if record.Target != "" {
			if err := dns.SetCNAME(ctx, opts, record.Zone, label, record.Target); err != nil {
				return err
			}
			continue
		}
		if err := dns.SetA(ctx, opts, record.Zone, label, record.IPv4); err != nil {
			return err
		}
		if err := dns.SetAAAA(ctx, opts, record.Zone, label, record.IPv6); err != nil {
			return err
		}
	}
	return nil
}
