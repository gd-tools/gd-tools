package deploy

import (
	"context"
	"errors"
	"fmt"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployServerDescribe = `Deploy certificate and system package updates

This command is intended for regular server maintenance, not initial setup.
Each server must be ready for application deployment.

Renew TLS certificates as needed, deploy them to the server, and reload affected services.
Update the operating system package lists and install available upgrades.

If no server is specified, all configured servers are processed sequentially.`

func DeployServerCmd(dctx *DeployContext) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "server [fqdn]",
		Short: "Deploy certificate and system package updates",
		Long:  deployServerDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployServerRun(cmd.Context(), dctx, args)
		},
		ValidArgsFunction: org.CompleteServers,
	}

	return cmd
}

func deployServerRun(ctx context.Context, dctx *DeployContext, args []string) error {
	org := dctx.Organization

	var servers []*resource.Server
	var errs []error

	if len(args) > 0 {
		srv, _, err := org.FindServer(args[0])
		if err != nil {
			return err
		}
		servers = append(servers, srv)
	} else {
		for index := range org.Servers {
			servers = append(servers, &org.Servers[index])
		}
	}

	for index, srv := range servers {
		if index > 0 {
			ui.Println()
		}

		dctx.Server = srv
		if err := serverUpdate(ctx, dctx); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", srv.FQDN(), err))
		}
	}

	return errors.Join(errs...)
}

func serverUpdate(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	srv := dctx.Server

	dctx.Breakpoint = ""
	dctx.Services.Reset()
	dctx.SystemOK = false
	dctx.EmailOK = false

	// Prepare the server and verify application readiness.
	if err := DeployPrepare(ctx, dctx); err != nil {
		return err
	}
	if !dctx.EmailOK {
		return fmt.Errorf("the system is not ready for maintenance")
	}

	// Update and upgrade system packages.
	dctx.Upgrade = true
	if err := basicsPackages(ctx, dctx); err != nil {
		return err
	}

	// Deploy certificates and reload affected services.
	if srv.FQDN() == org.MailFQDN() {
		if err := postfixDNS(ctx, dctx); err != nil {
			return err
		}

		// This includes the mailcare certificates.
		if err := dovecotDNS(ctx, dctx); err != nil {
			return err
		}

		for index := range org.Domains {
			dctx.Domain = &org.Domains[index]
			if err := discoveryDNS(ctx, dctx); err != nil {
				return err
			}
			if err := webmailDNS(ctx, dctx); err != nil {
				return err
			}
		}
	} else {
		if err := caddyCertificate(ctx, dctx); err != nil {
			return err
		}
	}

	for index := range org.WordPresses {
		dctx.WordPress = &org.WordPresses[index]
		if dctx.WordPress.ServerFQDN != srv.FQDN() {
			continue
		}
		if err := wordpressDNS(ctx, dctx); err != nil {
			return err
		}
	}

	for index := range org.Nextclouds {
		dctx.Nextcloud = &org.Nextclouds[index]
		if dctx.Nextcloud.ServerFQDN != srv.FQDN() {
			continue
		}
		if err := nextcloudDNS(ctx, dctx); err != nil {
			return err
		}
	}

	for index := range org.Redirects {
		dctx.Redirect = &org.Redirects[index]
		if dctx.Redirect.ServerFQDN != srv.FQDN() {
			continue
		}
		if err := redirectDNS(ctx, dctx); err != nil {
			return err
		}
	}

	// Restart services if needed.
	if err := restartServices(ctx, dctx); err != nil {
		return err
	}

	return nil
}
