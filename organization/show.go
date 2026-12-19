package organization

import (
	"strings"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showOrganizationDescribe = `Show the current organization.

The organization is the root object of a gd-tools repository.
It contains the organization settings and references all servers, domains,
accounts and other resources belonging to the repository.`

// ShowOrganizationCommand provides the show organization command.
func ShowOrganizationCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Show the current organization",
		Long:  showOrganizationDescribe,
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return ShowOrganizationRun()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func ShowOrganizationRun() error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	certs, err := org.CertificateNames()
	if err != nil {
		return err
	}

	ui.Printf("Name:          %s\n", org.DisplayName)
	ui.Printf("Origin:        %s\n", org.Origin)
	ui.Printf("Imprint URL:   %s\n", ui.Dash(org.ImprintURL))
	ui.Printf("Privacy URL:   %s\n", ui.Dash(org.PrivacyURL))
	ui.Printf("Logo file:     %s\n", ui.Dash(org.LogoFile))
	ui.Printf("Favicon:       %s\n", ui.Dash(org.Favicon))
	ui.Printf("Ubuntu Pro:    %s\n", ui.Hide(org.UbuntuPro))

	ui.Printf("\n")
	ui.Printf("Timezone:      %s\n", org.Timezone)
	ui.Printf("Language:      %s\n", org.Language)
	ui.Printf("Region:        %s\n", org.Region)

	ui.Printf("\n")
	ui.Printf("Deploy private key: %d bytes\n", len(org.DeployPrivate))
	ui.Printf("Deploy public key:  %s\n", strings.TrimSpace(org.DeployPublic))
	ui.Printf("ACME account key:   %d bytes\n", len(org.ACMEAccountKey))

	ui.Printf("\n")
	ui.Printf("Admin full name:     %s\n", org.AdminName)
	ui.Printf("Admin email:         %s\n", org.AdminEmail())
	ui.Printf("Admin password:      %s\n", ui.Hide(org.AdminPswd))
	ui.Printf("Mail server:         %s\n", org.MailFQDN())
	ui.Printf("Webmail server:      %s\n", org.WebmailFQDN())
	ui.Printf("Relay user name:     %s\n", org.RelayName)
	ui.Printf("Relay user email:    %s\n", org.RelayEmail())
	ui.Printf("Relay user password: %s\n", ui.Hide(org.RelayPswd))

	ui.Printf("postSRSd secret:     %s\n", ui.Hide(org.PostSRSdSecret))

	ui.Printf("\n")
	ui.Printf("CAA provider(s):    %s\n", ui.Dash(org.CAA))
	ui.Printf("DNS provider:       %s\n", ui.Dash(org.Provider))
	ui.Printf("Cloudflare key:     %s\n", ui.Hide(org.CloudflareKey))
	ui.Printf("Hetzner key:        %s\n", ui.Hide(org.HetznerKey))
	ui.Printf("IONOS key:          %s\n", ui.Hide(org.IonosKey))

	ui.Printf("\n")
	ui.Printf("SMTP2GO API key:    %s\n", ui.Hide(org.Smtp2goAPIKey))
	ui.Printf("SMTP2GO relay host: %s\n", org.Smtp2goHost)
	ui.Printf("SMTP2GO SASL user:  %s\n", org.Smtp2goUser)
	ui.Printf("SMTP2GO password:   %s\n", ui.Hide(org.Smtp2goPswd))

	ui.Printf("\n")
	ui.Printf("Spamhaus key:       %s\n", ui.Hide(org.SpamhausKey))
	ui.Printf("SpamRATS key:       %s\n", ui.Hide(org.SpamratsKey))
	ui.Printf("Account offset:     %s\n", org.AccountOffset)
	ui.Printf("Domain offset:      %s\n", org.DomainOffset)
	ui.Printf("Freemailers:        %s\n", strings.Join(org.Freemailers, ", "))

	if count := len(org.Servers); count > 0 {
		ui.Printf("\n")
		ui.Printf("Servers:\n")
		for _, srv := range org.Servers {
			if srv.FQDN() == org.CurrentFQDN {
				ui.Printf("  %s (current)\n", srv.FQDN())
			} else {
				ui.Printf("  %s\n", srv.FQDN())
			}
		}
	}

	if count := len(org.Domains); count > 0 {
		ui.Printf("\n")
		ui.Printf("Domains:\n")
		for _, dom := range org.Domains {
			ui.Printf("  %s\n", dom.DomName)
		}
	}

	if count := len(org.Accounts); count > 0 {
		ui.Printf("\n")
		ui.Printf("Accounts:\n")
		for _, acct := range org.Accounts {
			ui.Printf("  %s\n", acct.Email)
		}
	}

	if count := len(org.Nextclouds); count > 0 {
		ui.Printf("\n")
		ui.Printf("Nextclouds:\n")
		for _, nxt := range org.Nextclouds {
			printHostedApp(nxt.FQDN(), nxt.SlashSubDir(), nxt.ServerFQDN)
		}
	}

	if count := len(org.WordPresses); count > 0 {
		ui.Printf("\n")
		ui.Printf("WordPress:\n")
		for _, wpr := range org.WordPresses {
			printHostedApp(wpr.FQDN(), "", wpr.ServerFQDN)
		}
	}

	if count := len(org.Redirects); count > 0 {
		ui.Printf("\n")
		ui.Printf("Redirects:\n")
		for _, rdr := range org.Redirects {
			ui.Printf("  %s\n", rdr.FQDN())
		}
	}

	if len(certs) > 0 {
		ui.Printf("\n")
		ui.Printf("Certificates:\n")
		for _, name := range certs {
			ui.Printf("  %s\n", name)
		}
	}

	return nil
}

func printHostedApp(fqdn, subDir, serverFQDN string) {
	ui.Printf("  %s%s (%s)\n", fqdn, subDir, serverFQDN)
}
