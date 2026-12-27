package nextcloud

import (
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showNextcloudDescribe = `Show Nextcloud instances in the current organization

Without an argument, list the instances and their hosting servers.
`

func ShowNextcloudCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "nextcloud [fqdn]",
		Short: "Show an existing Nextcloud instance, or list all",
		Long:  showNextcloudDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showNextcloudRun(cmd, args)
		},
		ValidArgsFunction: org.CompleteNextclouds,
	}

	return cmd
}

func showNextcloudRun(cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, nxt := range org.Nextclouds {
			ui.Printf("Nextcloud: %s (%s)\n", nxt.FQDN(), nxt.ServerFQDN)
		}
		return nil
	}

	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", nxt.FQDN())
	ui.Printf("Server:        %s\n", nxt.ServerFQDN)
	// TODO ui.Printf("Initial admin password: %s\n", ui.Hide(nxt.AdminPassword))
	ui.Printf("Version:       %s\n", nxt.Version)
	if nxt.SubDir != "" {
		ui.Printf("Subdirectory:  %s\n", nxt.SubDir)
	}
	ui.Printf("Admin username: %s\n", nxt.AdminName)
	ui.Printf("Admin password: %s\n", ui.Hide(nxt.AdminPswd))
	ui.Printf("DB Password:    %s\n", ui.Hide(nxt.Password))
	ui.Printf("Instance ID:    %s\n", ui.Hide(nxt.Instance))
	ui.Printf("Password salt:  %s\n", ui.Hide(nxt.Salt))
	ui.Printf("Secret:         %s\n", ui.Hide(nxt.Secret))

	return nil
}
