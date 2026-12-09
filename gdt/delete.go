package main

import (
	"fmt"

	"github.com/gd-tools/gd-tools/account"
	"github.com/gd-tools/gd-tools/domain"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/nextcloud"
	"github.com/gd-tools/gd-tools/owncloud"
	"github.com/gd-tools/gd-tools/redirect"
	"github.com/gd-tools/gd-tools/reputation"
	"github.com/gd-tools/gd-tools/seafile"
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
		nextcloud.ResourceCommand("delete", "user"),
		nextcloud.ResourceCommand("delete", "group"),
		nextcloud.ResourceCommand("delete", "app"),
		nextcloud.ResourceCommand("delete", "folder"),
		nextcloud.ResourceCommand("delete", "grant"),
		server.DeleteServerCommand(lyt),
		domain.DeleteDomainCommand(lyt),
		account.DeleteAccountCommand(lyt),
		reputation.DeleteReputationCommand(lyt),
		seafile.DeleteSeafileCommand(),
		seafile.ResourceCommand("delete", "user"),
		seafile.ResourceCommand("delete", "group"),
		seafile.ResourceCommand("delete", "library"),
		seafile.ResourceCommand("delete", "grant"),
		nextcloud.DeleteNextcloudCommand(lyt),
		owncloud.DeleteOwnCloudCommand(lyt),
		wordpress.DeleteWordPressCommand(lyt),
		redirect.DeleteRedirectCommand(lyt),
	)

	return cmd
}

func deleteRun(lyt *layout.Layout, cmd *cobra.Command) error {
	return fmt.Errorf("please specify a resource type to delete")
}
