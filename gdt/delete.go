package main

import (
	"fmt"

	"github.com/gd-tools/gd-tools/account"
	"github.com/gd-tools/gd-tools/domain"
	"github.com/gd-tools/gd-tools/nextcloud"
	"github.com/gd-tools/gd-tools/organization"
	"github.com/gd-tools/gd-tools/redirect"
	"github.com/gd-tools/gd-tools/server"
	"github.com/gd-tools/gd-tools/wordpress"
	"github.com/spf13/cobra"
)

const deleteDescribe = `The delete command is used to delete resources.

A resource in this context can be anything from server to domain to account.`

func deleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <resource>",
		Short: "Delete an existing resource of a certain kind",
		Long:  deleteDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteRun()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		server.DeleteServerCommand(),

		// TODO delete certificate

		domain.DeleteDomainCommand(),
		account.DeleteAccountCommand(),
		organization.DeleteFreemailerCommand(),

		nextcloud.DeleteNextcloudCommand(),
		nextcloud.DeleteUserCommand(),
		nextcloud.DeleteGroupCommand(),
		nextcloud.DeleteAppCommand(),
		nextcloud.DeleteFolderCommand(),
		nextcloud.DeleteGrantCommand(),

		wordpress.DeleteWordPressCommand(),

		redirect.DeleteRedirectCommand(),
	)

	return cmd
}

func deleteRun() error {
	return fmt.Errorf("please specify a resource type to delete")
}
