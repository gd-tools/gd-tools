package certificate

import (
	"fmt"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createCertificateDescribe = `Create or renew a TLS certificate using ACME DNS-01.

The certificate and its private key are stored in the local
certificates directory. An existing valid certificate is reused.

If no DNS provider is specified, the organization's default provider is used.

Examples:
  gdt create certificate mail.example.org

  gdt create certificate mail.example.org \
    --provider hetzner \
    --san webmail.example.org \
    --san autodiscover.example.org`

func CreateCertificateCommand(lyt *layout.Layout) *cobra.Command {
	var provider string
	var sans []string

	cmd := &cobra.Command{
		Use:   "certificate <fqdn>",
		Short: "Create or renew a TLS certificate",
		Long:  createCertificateDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createCertificateRun(provider, args[0], sans)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.Flags().StringVar(&provider, "provider", "", dns.ActualProvider)
	cmd.Flags().StringSliceVar(&sans, "san", nil, "additional certificate domain names")

	dns.AddProviderOptions(cmd)

	return cmd
}

func createCertificateRun(provider, fqdn string, sans []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	domains := append([]string{fqdn}, sans...)

	ui.Action(fmt.Sprintf("ensuring certificate for %q", fqdn))

	if err := org.EnsureCertificate(provider, domains...); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("certificate for %q is valid", fqdn))

	return nil
}
