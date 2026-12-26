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

const describeUpdate = `Update resources in the local configuration

A resource can be an organization, server, domain, account, or application.
Changes are made to the local configuration only.
Use the deploy command to apply these changes to the target servers.`

func updateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <resource>",
		Short: "Update an existing resource of a certain kind",
		Long:  describeUpdate,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		organization.UpdateOrganizationCommand(),
		server.UpdateServerCommand(),

		// TODO update certificate

		domain.UpdateDomainCommand(),
		account.UpdateAccountCommand(),

		nextcloud.UpdateNextcloudCommand(),

		wordpress.UpdateWordPressCommand(),

		redirect.UpdateRedirectCommand(),
	)

	return cmd
}

func runUpdate() error {
	return fmt.Errorf("please specify a resource type to update")
}
