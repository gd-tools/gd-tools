package deploy

import (
	"context"
	"errors"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	FlagServer      = "server"
	FlagTimeout     = "timeout"
	FlagSkipDNS     = "skip-dns"
	FlagSkipMX      = "skip-mx"
	FlagSkipSmtp2go = "skip-smtp2go"
	FlagUpgrade     = "upgrade"
	FlagPull        = "pull"
)

const appPullHelp = "pull fresh images for the selected services before starting containers (default: pull only missing images)"

var (
	ErrOnlyOnMailServer = errors.New("email deployment is only available on the mail server")
)

const deployDescribe = `Deploy the current server or a selected system or application component.

Without a subcommand, prepare the selected server by installing or updating the deployment agent when needed.
Component subcommands run their prerequisites before applying their own configuration.

Each organization has one mail server, identified by its configured mail hostname and primary domain.
Use 'gdt deploy email' on that server.`

// DeployContext is the runtime environment for deployment.
type DeployContext struct {
	Layout       *layout.Layout
	Organization *resource.Organization
	Server       *resource.Server
	Domain       *resource.Domain
	Nextcloud    *resource.Nextcloud
	WordPress    *resource.WordPress
	Redirect     *resource.Redirect

	ServerFQDN  string
	Timeout     int
	SkipDNS     bool
	SkipMX      bool
	SkipSmtp2go bool
	Upgrade     bool
	Pull        bool

	Breakpoint string
	Services   protocol.Builder
	AppReady   bool
	caddyFiles []protocol.File
}

func (dctx DeployContext) IsMailServer() bool {
	if dctx.Server == nil || dctx.Organization == nil {
		return false
	}

	return dctx.Server.FQDN() == dctx.Organization.MailFQDN()
}

func DeployCommand(lyt *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	dctx := DeployContext{
		Layout: lyt,
	}

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy system and/or application components",
		Long:  deployDescribe,
		Args:  cobra.NoArgs,

		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := ui.Configure(cmd); err != nil {
				return err
			}
			return deployConfigure(cmd, args, &dctx)
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return deployPrepareRun(cmd.Context(), &dctx)
		},

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	flags := cmd.PersistentFlags()

	flags.String(FlagServer, org.CurrentFQDN, "select this server for deployment")
	_ = cmd.RegisterFlagCompletionFunc(FlagServer, org.CompleteServers)

	flags.Int(FlagTimeout, 10, "timeout for the 'hello' mTLS request in seconds")
	flags.Bool(FlagSkipDNS, false, "do not apply DNS changes to the provider")
	flags.Bool(FlagSkipSmtp2go, false, "do not contact the SMTP2GO API")
	flags.Bool(FlagSkipMX, false, "do not apply MX changes to the DNS provider")
	flags.BoolP(FlagUpgrade, "u", false, "run 'apt-get upgrade -y' after 'apt-get update'")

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
		DeployPostfixCmd(&dctx),
		DeployDovecotCmd(&dctx),
		DeployRspamdCmd(&dctx),
		DeployWebmailCmd(&dctx),

		DeployNextcloudCmd(&dctx),
		DeployWordPressCmd(&dctx),
		DeployRedirectCmd(&dctx),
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

	dctx.ServerFQDN, err = flags.GetString(FlagServer)
	if err != nil {
		return err
	}

	srv, _, err := org.FindServer(dctx.ServerFQDN)
	if err != nil {
		return err
	}
	dctx.Server = srv

	dctx.Timeout, _ = flags.GetInt(FlagTimeout)
	dctx.SkipDNS, _ = flags.GetBool(FlagSkipDNS)
	dctx.SkipMX, _ = flags.GetBool(FlagSkipMX)
	dctx.SkipSmtp2go, _ = flags.GetBool(FlagSkipSmtp2go)
	dctx.Upgrade, _ = flags.GetBool(FlagUpgrade)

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
