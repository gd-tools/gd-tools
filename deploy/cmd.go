package deploy

import (
	"context"
	"errors"
	"fmt"
	"time"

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
	FlagPull        = "pull"
)

const appPullHelp = "pull fresh images for the selected services before starting containers (default: pull only missing images)"

var (
	ErrOnlyOnMailServer = errors.New("email deployment is only available on mail servers")
)

const deployDescribe = `Deploy the current server or a selected system or application component.

Without a subcommand, prepare the selected server by installing or updating
the deployment agent when needed.
Component subcommands run their prerequisites before applying their own
configuration.

Each organization has one mail server, identified by its configured mail
hostname and primary domain.
Use 'gdt deploy email' on that server.`

// DeployContext is the runtime environment for deployment.
type DeployContext struct {
	Layout       *layout.Layout
	Organization *resource.Organization
	Server       *resource.Server
	Domain       *resource.Domain
	Nextcloud    *resource.Nextcloud
	OwnCloud     *resource.OwnCloud
	WordPress    *resource.WordPress
	Seafile      *resource.Seafile
	Redirect     *resource.Redirect

	Timeout     int
	SkipDNS     bool
	SkipMX      bool
	SkipSmtp2go bool
	Upgrade     bool
	Pull        bool

	Breakpoint      string
	Services        protocol.Builder
	mailConfiguring bool
	caddyFiles      []protocol.File
}

func (dctx DeployContext) IsMailServer() bool {
	if dctx.Server == nil || dctx.Organization == nil {
		return false
	}

	return dctx.Server.FQDN() == dctx.Organization.MailFQDN()
}

func DeployCommand(lyt *layout.Layout) *cobra.Command {
	dctx := &DeployContext{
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
			return deployConfigure(cmd, args, dctx)
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return deployPrepareRun(cmd.Context(), dctx)
		},

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	flags := cmd.PersistentFlags()
	flags.Int(FlagTimeout, 10,
		"timeout for the 'hello' mTLS request in seconds")
	flags.Bool(FlagSkipDNS, false,
		"do not apply DNS changes to the provider")
	flags.Bool(FlagSkipSmtp2go, false,
		"do not contact the SMTP2GO API")
	flags.Bool(FlagSkipMX, false,
		"do not apply MX changes to the DNS provider")
	flags.BoolP(FlagUpgrade, "u", false,
		"run 'apt-get upgrade -y' after 'apt-get update'")

	cmd.AddCommand(
		DeploySystemCmd(dctx),
		DeployBasicsCmd(dctx),
		DeployDirectoriesCmd(dctx),
		DeployDNSCmd(dctx),
		DeployCaddyCmd(dctx),
		DeployBackupCmd(dctx),

		DeployEmailCmd(dctx),
		DeployUnboundCmd(dctx),
		DeployDiscoveryCmd(dctx),
		DeployOpenDKIMCmd(dctx),
		DeployPostSRSdCmd(dctx),
		DeployPostfixCmd(dctx),
		DeployDovecotCmd(dctx),
		DeployRspamdCmd(dctx),
		DeployWebmailCmd(dctx),

		DeployNextcloudCmd(dctx),
		DeployOwnCloudCmd(dctx),
		DeployWordPressCmd(dctx),
		DeploySeafileCmd(dctx),
		DeployRedirectCmd(dctx),
	)

	return cmd
}

func deployConfigure(cmd *cobra.Command, args []string, dctx *DeployContext) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	dctx.Organization = org

	srv, err := dctx.resolveTarget(cmd.Name(), args)
	if err != nil {
		return err
	}
	if srv == nil {
		return fmt.Errorf("no hosting server for %s", cmd.Name())
	}
	dctx.Server = srv

	flags := cmd.Flags()
	dctx.Timeout, _ = flags.GetInt(FlagTimeout)
	dctx.SkipDNS, _ = flags.GetBool(FlagSkipDNS)
	dctx.SkipMX, _ = flags.GetBool(FlagSkipMX)
	dctx.SkipSmtp2go, _ = flags.GetBool(FlagSkipSmtp2go)
	dctx.Upgrade, _ = flags.GetBool(FlagUpgrade)

	return nil
}

// resolveTarget selects an app's host before any deployment prerequisite runs.
func (dctx *DeployContext) resolveTarget(command string, args []string) (*resource.Server, error) {
	org := dctx.Organization
	switch command {
	case "nextcloud":
		nxt, _, err := org.FindNextcloud(args[0])
		if err != nil {
			return nil, err
		}
		dctx.Nextcloud = nxt
		return nxt.Server, nil
	case "owncloud":
		ocl, _, err := org.FindOwnCloud(args[0])
		if err != nil {
			return nil, err
		}
		dctx.OwnCloud = ocl
		return ocl.Server, nil
	case "wordpress":
		wpr, _, err := org.FindWordPress(args[0])
		if err != nil {
			return nil, err
		}
		dctx.WordPress = wpr
		return wpr.Server, nil
	case "seafile":
		sea, _, err := org.FindSeafile(args[0])
		if err != nil {
			return nil, err
		}
		dctx.Seafile = sea
		return sea.Server, nil
	case "redirect":
		fqdn := args[0]
		if err := resource.ValidateDomainName(&fqdn); err != nil {
			return nil, err
		}
		rdr, _, err := org.FindRedirect(fqdn)
		if err != nil {
			return nil, err
		}
		dctx.Redirect = rdr
		return rdr.Server, nil
	default:
		return org.LoadCurrentServer()
	}
}

func (dctx *DeployContext) finishAppDeployment(err error) error {
	if err != nil || ui.Dry() {
		return err
	}
	return dctx.Organization.SaveCurrentServer(dctx.Server.FQDN())
}

// restartServices applies service changes and publishes the accumulated Caddy configuration.
func restartServices(ctx context.Context, dctx *DeployContext) error {
	if ui.Dry() {
		return nil
	}

	req := protocol.Request{Files: dctx.caddyFiles}
	if len(req.Files) > 0 {
		req.Reload.Ensure("caddy", nil)
	}
	if dctx.mailConfiguring {
		req.MailDeployment = protocol.MailDeploymentCommit
	} else if dctx.Services.IsEmpty() && len(req.Files) == 0 {
		return nil
	}

	for _, service := range dctx.Services.Lines() {
		req.Reload.Ensure(service, nil)
	}

	if len(req.Files) > 0 {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		if err := waitForCaddyDNS(ctx, func(ctx context.Context) (*protocol.Response, error) {
			return Send(ctx, dctx, &req)
		}, waitDNSRetry); err != nil {
			return err
		}
	} else if _, err := Send(ctx, dctx, &req); err != nil {
		return err
	}
	dctx.mailConfiguring = false
	dctx.caddyFiles = nil

	return nil
}

func waitForCaddyDNS(ctx context.Context, send func(context.Context) (*protocol.Response, error), wait func(context.Context) error) error {
	var pending string
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("Caddy DNS readiness: %w (last status: %s)", err, pending)
		}
		resp, err := send(ctx)
		if err != nil {
			if ctx.Err() != nil && pending != "" {
				return fmt.Errorf("Caddy DNS readiness: %w (last status: %s)", ctx.Err(), pending)
			}
			return err
		}
		if resp.DNSPending == "" {
			return nil
		}
		if resp.DNSPending != pending {
			pending = resp.DNSPending
			ui.Action("waiting for public DNS before activating Caddy: " + pending)
		}
		if err := wait(ctx); err != nil {
			return fmt.Errorf("Caddy DNS readiness: %w (last status: %s)", err, pending)
		}
	}
}

func waitDNSRetry(ctx context.Context) error {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// updateFirewall sends the target's desired allow rules. Existing rules are retained.
func updateFirewall(ctx context.Context, dctx *DeployContext) error {
	srv := dctx.Server
	req := protocol.Request{}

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
