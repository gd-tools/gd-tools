package organization

import (
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showOrganizationDescribe = `Show the current organization.

The organization is the root object of a gd-tools repository.
It contains the organization settings and references all servers, domains,
accounts and other resources belonging to the repository.`

// ShowOrganizationCommand provides the show organization command.
func ShowOrganizationCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Show the current organization",
		Long:  showOrganizationDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return ShowOrganizationRun(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func ShowOrganizationRun(_ *layout.Layout, cmd *cobra.Command) error {
	org, err := resource.GetOrganization(true)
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
	ui.Printf("LDAP bind password:  %s\n", ui.Hide(org.AppPassword))

	ui.Printf("\n")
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

	if count := len(org.AppUsers); count > 0 {
		ui.Printf("\n")
		ui.Printf("App users:\n")
		for _, usr := range org.AppUsers {
			ui.Printf("  %s (%s)\n", usr.Login, usr.FullName())
		}
	}

	if count := len(org.AppGroups); count > 0 {
		ui.Printf("\n")
		ui.Printf("App groups:\n")
		for _, grp := range org.AppGroups {
			ui.Printf("  %s (%s)\n", grp.Name, grp.MemberList(","))
		}
	}

	if count := len(org.Servers); count > 0 {
		ui.Printf("\n")
		ui.Printf("Servers:\n")
		for _, srv := range org.Servers {
			if srv.FQDN() == org.CurrentServer {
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

	if count := len(org.Reputations); count > 0 {
		ui.Printf("\n")
		ui.Printf("Reputations:\n")
		for _, rep := range org.Reputations {
			ui.Printf("  %s\n", rep.Domain)
		}
	}

	if count := len(org.Nextclouds); count > 0 {
		ui.Printf("\n")
		ui.Printf("Nextclouds:\n")
		for _, nxt := range org.Nextclouds {
			printHostedApp(nxt.FQDN(), nxt.SlashSubDir(), nxt.ServerFQDN)
		}
	}

	if count := len(org.OwnClouds); count > 0 {
		ui.Printf("\n")
		ui.Printf("OwnClouds:\n")
		for _, ocl := range org.OwnClouds {
			printHostedApp(ocl.FQDN(), "", ocl.ServerFQDN)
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

	return nil
}

func printHostedApp(fqdn, subDir, serverFQDN string) {
	ui.Printf("  %s%s (%s)\n", fqdn, subDir, serverFQDN)
}
