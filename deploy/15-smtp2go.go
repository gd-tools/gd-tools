package deploy

import (
	"context"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/smtp2go"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	Smtp2goPort = 587
)

const deploySmtp2goDescribe = `Deploy SMTP2GO sender domains

The command registers and verifies SMTP2GO sender domains
for a specific domain or all domains enabled for SMTP2GO.`

func DeploySmtp2goCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "15-smtp2go [domain]",
		Short: "Deploy SMTP2GO sender domains",
		Long:  deploySmtp2goDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return deploySmtp2goRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: org.CompleteDomains,
	}

	return cmd
}

func deploySmtp2goRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployPostSRSdRun(ctx, dctx, false); err != nil {
		return err
	}

	if err := smtp2goDomains(ctx, dctx); err != nil {
		return err
	}

	if finish {
		if err := restartServices(ctx, dctx); err != nil {
			return err
		}
	}

	return nil
}

func smtp2goDomains(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization

	if dctx.SkipSmtp2go {
		ui.Skip("skipping SMTP2GO sender domains")
		return nil
	}

	var domains []*resource.Domain

	if dctx.Domain != nil {
		if !dctx.Domain.Smtp2go {
			return fmt.Errorf("SMTP2GO is not enabled for %q", dctx.Domain.DomainName)
		}
		domains = append(domains, dctx.Domain)
	} else {
		for index := range org.Domains {
			dom := &org.Domains[index]
			if dom.Smtp2go {
				domains = append(domains, dom)
			}
		}
	}

	if len(domains) == 0 {
		return nil
	}

	if ui.Dry() {
		for _, dom := range domains {
			ui.DryShow("deploying SMTP2GO for " + dom.DomainName)
		}
		return nil
	}

	client := smtp2go.Client{
		APIKey: org.Smtp2goAPIKey,
	}

	registered, err := client.ViewDomains(ctx)
	if err != nil {
		return err
	}

	known := make(map[string]smtp2go.Domain, len(registered))

	for _, info := range registered {
		known[info.FullDomain] = info
	}

	// Register missing sender domains and configure their DNS records.
	for _, dom := range domains {
		info, exists := known[dom.DomainName]

		if exists {
			ui.Verified("SMTP2GO sender domain " + dom.DomainName + " is registered")
		} else {
			if dctx.SkipDNS {
				return fmt.Errorf("SMTP2GO sender domain %q is not registered", dom.DomainName)
			}

			ui.Action("registering SMTP2GO sender domain " + dom.DomainName)
			added, err := client.AddDomain(ctx, dom.DomainName)
			if err != nil {
				return err
			}

			info = *added
		}

		if err := smtp2goDomainDNS(ctx, dctx, dom, info); err != nil {
			return err
		}
	}

	// Verify all sender domains after configuring all DNS records.
	var pending []string

	for _, dom := range domains {
		info, err := client.VerifyDomain(ctx, dom.DomainName)
		if err != nil {
			return err
		}

		if info.Verified() {
			ui.Verified("SMTP2GO sender domain " + dom.DomainName + " is verified")
		} else {
			pending = append(pending, dom.DomainName)
		}
	}

	if len(pending) > 0 {
		return fmt.Errorf(
			"SMTP2GO verification pending for %s - allow time for DNS propagation and run deployment again",
			strings.Join(pending, ", "),
		)
	}

	return nil
}

func smtp2goDomainDNS(ctx context.Context, dctx *DeployContext, dom *resource.Domain, info smtp2go.Domain) error {
	if dctx.SkipDNS {
		ui.Skip("skipping SMTP2GO DNS for " + dom.DomainName)
		return nil
	}

	if info.DKIMSelector == "" || info.DKIMExpected == "" || info.RPathSelector == "" || info.RPathExpected == "" {
		return fmt.Errorf("incomplete SMTP2GO DNS information for %q", dom.DomainName)
	}

	if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, info.DKIMSelector+"._domainkey", info.DKIMExpected); err != nil {
		return err
	}

	if err := dns.SetCNAME(ctx, dom.Provider, dom.DomainName, info.RPathSelector, info.RPathExpected); err != nil {
		return err
	}

	return nil
}
