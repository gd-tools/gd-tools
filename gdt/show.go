package main

import (
	"github.com/gd-tools/gd-tools/account"
	"github.com/gd-tools/gd-tools/certificate"
	"github.com/gd-tools/gd-tools/domain"
	"github.com/gd-tools/gd-tools/freemailer"
	"github.com/gd-tools/gd-tools/nextcloud"
	"github.com/gd-tools/gd-tools/organization"
	"github.com/gd-tools/gd-tools/redirect"
	"github.com/gd-tools/gd-tools/server"
	"github.com/gd-tools/gd-tools/wordpress"
	"github.com/spf13/cobra"
)

const describeShow = `The show command is used to display information.

Without any argument, the entire resource tree of the organization is listed.
A resource in this context can be anything from server to domain to account.`

func showCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show [resource]",
		Short: "Display information about a resource",
		Long:  describeShow,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runShow()
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.AddCommand(
		organization.ShowOrganizationCommand(),
		server.ShowServerCommand(),

		certificate.ShowCertificateCommand(),

		domain.ShowDomainCommand(),
		account.ShowAccountCommand(),
		freemailer.ShowFreemailerCommand(),

		nextcloud.ShowNextcloudCommand(),
		nextcloud.ShowUserCommand(),
		nextcloud.ShowGroupCommand(),
		nextcloud.ShowAppCommand(),
		nextcloud.ShowFolderCommand(),
		nextcloud.ShowGrantCommand(),

		wordpress.ShowWordPressCommand(),

		redirect.ShowRedirectCommand(),
	)

	return cmd
}

func runShow() error {
	return organization.ShowOrganizationRun()
}
