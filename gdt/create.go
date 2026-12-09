package main

import (
	"fmt"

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

const describeCreate = `The create command is used to create resources.

A resource in this context can be anything from organization to server to
domain to account.`

func createCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <resource>",
		Short: "Create a new resource of a certain kind",
		Long:  describeCreate,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCreate(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		nextcloud.ResourceCommand("create", "user"),
		nextcloud.ResourceCommand("create", "group"),
		nextcloud.ResourceCommand("create", "app"),
		nextcloud.ResourceCommand("create", "folder"),
		nextcloud.ResourceCommand("create", "grant"),
		organization.CreateOrganizationCommand(lyt),
		server.CreateServerCommand(lyt),

		domain.CreateDomainCommand(lyt),
		account.CreateAccountCommand(lyt),
		reputation.CreateReputationCommand(lyt),

		seafile.CreateSeafileCommand(),
		seafile.ResourceCommand("create", "user"),
		seafile.ResourceCommand("create", "group"),
		seafile.ResourceCommand("create", "library"),
		seafile.ResourceCommand("create", "grant"),
		nextcloud.CreateNextcloudCommand(lyt),

		owncloud.CreateOwnCloudCommand(lyt),

		wordpress.CreateWordPressCommand(lyt),

		redirect.CreateRedirectCommand(lyt),
	)

	return cmd
}

func runCreate(lyt *layout.Layout, cmd *cobra.Command) error {
	return fmt.Errorf("please specify a resource type to create")
}
