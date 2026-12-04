package nextcloud

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showNextcloudDescribe = `Show Nextcloud instances in the current organization.

Without an argument, list the instances and their hosting servers.
Provide an instance FQDN to show its configuration, apps, users, groups,
folders and grants. This also selects its hosting server.`

func ShowNextcloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud [fqdn]",
		Short: "Show an existing Nextcloud instance",
		Long:  showNextcloudDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showNextcloudRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showNextcloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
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
	if err := org.SaveCurrentServer(nxt.ServerFQDN); err != nil {
		return err
	}

	ui.Printf("FQDN:          %s\n", nxt.FQDN())
	ui.Printf("Server:        %s\n", nxt.ServerFQDN)
	ui.Printf("Version:       %s\n", nxt.Version)
	if nxt.SubDir != "" {
		ui.Printf("Subdirectory:  %s\n", nxt.SubDir)
	}
	ui.Printf("Admin:         %s\n", nxt.Admin)
	ui.Printf("Password:      %s\n", ui.Hide(nxt.Password))
	ui.Printf("Instance ID:   %s\n", ui.Hide(nxt.Instance))
	ui.Printf("Password salt: %s\n", ui.Hide(nxt.Salt))
	ui.Printf("Secret:        %s\n", ui.Hide(nxt.Secret))

	for _, app := range nxt.Apps {
		ui.Printf("App:           %s\n", app)
	}

	for _, folder := range nxt.Folders {
		ui.Printf("Folder:        %s\n", folder)
	}

	for _, grant := range nxt.Grants {
		ui.Printf("Grant:         %s -> %s\n", grant.Group, grant.Folder)
	}

	return nil
}
