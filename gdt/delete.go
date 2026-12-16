package main

import (
	"fmt"

	"github.com/gd-tools/gd-tools/account"
	"github.com/gd-tools/gd-tools/domain"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/nextcloud"
	"github.com/gd-tools/gd-tools/organization"
	"github.com/gd-tools/gd-tools/redirect"
	"github.com/gd-tools/gd-tools/server"
	"github.com/gd-tools/gd-tools/wordpress"
	"github.com/spf13/cobra"
)

const deleteDescribe = `The delete command is used to delete resources.

A resource in this context can be anything from server to domain to account.`

func deleteCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <resource>",
		Short: "Delete an existing resource of a certain kind",
		Long:  deleteDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteRun(lyt, cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		server.DeleteServerCommand(lyt),

		domain.DeleteDomainCommand(lyt),
		account.DeleteAccountCommand(lyt),
		organization.DeleteFreemailerCommand(),

		nextcloud.DeleteNextcloudCommand(lyt),
		nextcloud.DeleteUserCommand(),
		nextcloud.DeleteGroupCommand(),
		nextcloud.DeleteAppCommand(),
		nextcloud.DeleteFolderCommand(),
		nextcloud.DeleteGrantCommand(),

		wordpress.DeleteWordPressCommand(lyt),

		redirect.DeleteRedirectCommand(lyt),
	)

	return cmd
}

func deleteRun(lyt *layout.Layout, cmd *cobra.Command) error {
	return fmt.Errorf("please specify a resource type to delete")
}
