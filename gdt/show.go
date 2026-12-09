package main

import (
	"github.com/gd-tools/gd-tools/account"
	"github.com/gd-tools/gd-tools/domain"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/nextcloud"
	"github.com/gd-tools/gd-tools/organization"
	"github.com/gd-tools/gd-tools/owncloud"
	"github.com/gd-tools/gd-tools/redirect"
	"github.com/gd-tools/gd-tools/reputation"
	"github.com/gd-tools/gd-tools/seafile"
	"github.com/gd-tools/gd-tools/server"
	"github.com/gd-tools/gd-tools/wordpress"
	"github.com/spf13/cobra"
)

const describeShow = `The show command is used to display information.

Without any argument, the entire resource tree of the organization is
listed.
A resource in this context can be anything from server to domain to account.`

func showCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show [resource]",
		Short: "Display information about a resource",
		Long:  describeShow,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runShow(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		nextcloud.ResourceCommand("show", "user"),
		nextcloud.ResourceCommand("show", "group"),
		nextcloud.ResourceCommand("show", "app"),
		nextcloud.ResourceCommand("show", "folder"),
		nextcloud.ResourceCommand("show", "grant"),
		organization.ShowOrganizationCommand(lyt),
		server.ShowServerCommand(lyt),
		domain.ShowDomainCommand(lyt),
		account.ShowAccountCommand(lyt),
		reputation.ShowReputationCommand(lyt),

		seafile.ShowSeafileCommand(),
		seafile.ResourceCommand("show", "user"),
		seafile.ResourceCommand("show", "group"),
		seafile.ResourceCommand("show", "library"),
		seafile.ResourceCommand("show", "grant"),
		nextcloud.ShowNextcloudCommand(lyt),
		owncloud.ShowOwnCloudCommand(lyt),
		wordpress.ShowWordPressCommand(lyt),
		redirect.ShowRedirectCommand(lyt),
	)

	return cmd
}

func runShow(lyt *layout.Layout, cmd *cobra.Command) error {
	return organization.ShowOrganizationRun(lyt, cmd)
}
