package deploy

import (
	"context"
	"fmt"
	"os"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	FlagTimeout     = "timeout"
	FlagSkipDNS     = "skip-dns"
	FlagSkipMX      = "skip-mx"
	FlagSkipSmtp2go = "skip-smtp2go"
	FlagUpgrade     = "upgrade"
	FlagServer      = "server"
)

const deployDescribe = `Deploy a selected system or application component.

Without a subcommand, prepare the server by installing or updating the deployment agent when needed.
Component subcommands run their prerequisites before applying their own configuration.

Each organization has one mail server, identified by its configured mail hostname and primary domain.
Any email related deployment command implicitly select this server.`

// DeployContext is the runtime environment for deployment.
type DeployContext struct {
	Layout       *layout.Layout
	Organization *resource.Organization
	Server       *resource.Server
	Domain       *resource.Domain
	Nextcloud    *resource.Nextcloud
	WordPress    *resource.WordPress
	Redirect     *resource.Redirect

	Timeout     int
	SkipDNS     bool
	SkipMX      bool
	SkipSmtp2go bool
	Upgrade     bool
	Policy      string

	Breakpoint string
	Services   protocol.Builder
	SystemOK   bool
	EmailOK    bool
}

func DeployCommand(lyt *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	dctx := DeployContext{
		Layout: lyt,
	}

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "`Deploy a selected system or application component",
		Long:  deployDescribe,
		Args:  cobra.NoArgs,

		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := ui.Configure(cmd); err != nil {
				return err
			}
			return deployConfigure(cmd, args, &dctx)
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return DeployPrepare(cmd.Context(), &dctx)
		},

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	flags := cmd.PersistentFlags()

	flags.Int(FlagTimeout, 10, "timeout for the 'hello' mTLS request in seconds")
	flags.Bool(FlagSkipDNS, false, "do not apply DNS changes to the provider")
	flags.Bool(FlagSkipSmtp2go, false, "do not contact the SMTP2GO API")
	flags.Bool(FlagSkipMX, false, "do not apply MX changes to the DNS provider")
	flags.BoolP(FlagUpgrade, "u", false, "upgrade system packages and pull updated Docker images")

	flags.String(FlagServer, os.Getenv("GDT_SERVER"), "target server (defaults to GDT_SERVER)")
	_ = cmd.RegisterFlagCompletionFunc(FlagServer, org.CompleteServers)

	cmd.AddCommand(
		DeploySystemCmd(&dctx),
		DeployBasicsCmd(&dctx),
		DeployDirectoriesCmd(&dctx),
		DeployDNSCmd(&dctx),
		DeployCaddyCmd(&dctx),
		DeployBackupCmd(&dctx),

		DeployEmailCmd(&dctx),
		DeployUnboundCmd(&dctx),
		DeployDiscoveryCmd(&dctx),
		DeployOpenDKIMCmd(&dctx),
		DeployPostSRSdCmd(&dctx),
		DeploySmtp2goCmd(&dctx),
		DeployPostfixCmd(&dctx),
		DeployDovecotCmd(&dctx),
		DeployRspamdCmd(&dctx),
		DeployWebmailCmd(&dctx),
		DeploySelfcareCmd(&dctx),

		DeployNextcloudCmd(&dctx),

		DeployWordPressCmd(&dctx),

		DeployRedirectCmd(&dctx),

		// Special case: maintenance, not installation
		DeployServerCmd(&dctx),
	)

	return cmd
}

// deployConfigure fills the deploy context with Organization and Server.
func deployConfigure(cmd *cobra.Command, args []string, dctx *DeployContext) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	dctx.Organization = org

	flags := cmd.Flags()
	dctx.Timeout, _ = flags.GetInt(FlagTimeout)
	dctx.SkipDNS, _ = flags.GetBool(FlagSkipDNS)
	dctx.SkipMX, _ = flags.GetBool(FlagSkipMX)
	dctx.SkipSmtp2go, _ = flags.GetBool(FlagSkipSmtp2go)
	dctx.Upgrade, _ = flags.GetBool(FlagUpgrade)

	if dctx.Upgrade {
		dctx.Policy = "always"
	} else {
		dctx.Policy = "missing"
	}

	switch cmd.Name() {
	case "email", "11-unbound", "13-opendkim", "14-postsrsd", "16-postfix", "17-dovecot", "18-rspamd":
		if dctx.Server = org.MailServer; dctx.Server == nil {
			return fmt.Errorf("there is no mail server")
		}

	case "12-discovery", "15-smtp2go", "19-webmail", "20-selfcare":
		if len(args) > 0 {
			dctx.Domain, _, err = org.FindDomain(args[0])
			if err != nil {
				return err
			}
		}
		if dctx.Server = org.MailServer; dctx.Server == nil {
			return fmt.Errorf("there is no mail server")
		}

	case "nextcloud":
		dctx.Nextcloud, _, err = org.FindNextcloud(args[0])
		if err != nil {
			return err
		}
		if dctx.Server = dctx.Nextcloud.Server; dctx.Server == nil {
			return fmt.Errorf("there is no mail server")
		}

	case "wordpress":
		dctx.WordPress, _, err = org.FindWordPress(args[0])
		if err != nil {
			return err
		}
		if dctx.Server = dctx.WordPress.Server; dctx.Server == nil {
			return fmt.Errorf("there is no mail server")
		}

	case "redirect":
		dctx.Redirect, _, err = org.FindRedirect(args[0])
		if err != nil {
			return err
		}
		if dctx.Server = dctx.Redirect.Server; dctx.Server == nil {
			return fmt.Errorf("there is no mail server")
		}

	case "deploy", "system", "01-basics", "02-directories", "03-dns", "04-caddy", "05-backup":
		dctx.Server, err = org.SelectServer(cmd, nil)
		if err != nil {
			return err
		}

	case "server":
		return nil // update all servers if no argument is given

	default:
		panic("subcommand not known to deployConfigure: " + cmd.Name())
	}

	if dctx.Server == nil {
		panic("unable to locate server for deployment")
	}

	return nil
}

// restartServices applies service changes.
func restartServices(ctx context.Context, dctx *DeployContext) error {
	req := protocol.Request{}

	if ui.Dry() {
		return nil
	}

	if dctx.Services.IsEmpty() {
		return nil
	}

	for _, service := range dctx.Services.Lines() {
		req.Reload.Ensure(service, nil)
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}

// updateFirewall sends the target's desired allow rules. Existing rules are retained.
func updateFirewall(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	req := protocol.Request{}

	if ui.Dry() {
		ui.DryShow("applying firewall rules")
		return nil
	}

	if len(srv.FireRules) == 0 {
		return nil
	}

	for _, rule := range srv.FireRules {
		req.Firewall.Ensure(rule)
	}

	if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}

	return nil
}
