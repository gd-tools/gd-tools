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

const describeUpdate = `The update command is used to update resources.

A resource in this context can be anything from organization to server to
domain to account.`

func updateCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <resource>",
		Short: "Update an existing resource of a certain kind",
		Long:  describeUpdate,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		nextcloud.UpdateUserCommand(),
		nextcloud.UpdateGroupCommand(),
		nextcloud.UpdateAppCommand(),
		nextcloud.UpdateFolderCommand(),
		nextcloud.UpdateGrantCommand(),
		organization.UpdateOrganizationCommand(lyt),
		server.UpdateServerCommand(lyt),

		domain.UpdateDomainCommand(lyt),
		account.UpdateAccountCommand(lyt),
		reputation.UpdateReputationCommand(lyt),

		seafile.UpdateSeafileCommand(),
		seafile.UpdateUserCommand(),
		seafile.UpdateGroupCommand(),
		seafile.UpdateLibraryCommand(),
		seafile.UpdateGrantCommand(),
		nextcloud.UpdateNextcloudCommand(lyt),
		owncloud.UpdateOwnCloudCommand(lyt),

		wordpress.UpdateWordPressCommand(lyt),
		redirect.UpdateRedirectCommand(lyt),
	)

	return cmd
}

func runUpdate(lyt *layout.Layout, cmd *cobra.Command) error {
	return fmt.Errorf("please specify a resource type to update")
}
