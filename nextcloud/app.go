package nextcloud

import (
	"fmt"
	"sort"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createNextAppDescribe = `Add an app to a Nextcloud instance.

Provide the Nextcloud instance FQDN followed by the app ID.
Each app ID can be added once per instance.

This command saves the app ID in the organization configuration.
Run 'gdt deploy nextcloud <fqdn>' to install or enable the configured app on the
hosting server.`

func CreateNextAppCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud:app <fqdn> <name>",
		Short: "Add a Nextcloud app",
		Long:  createNextAppDescribe,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return resource.ValidateNotEmpty("Nextcloud app ID", &args[1])
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextAppRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

	return cmd
}

func createNextAppRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}

	name := args[1]
	for _, exist := range nxt.Apps {
		if exist == name {
			return fmt.Errorf("Nextcloud app %q already exists", name)
		}
	}

	ui.Reset()
	ui.Action(fmt.Sprintf("adding Nextcloud app %q", name))
	ui.Print(ui.String())

	nxt.Apps = append(nxt.Apps, name)
	sort.Strings(nxt.Apps)

	if err := org.SaveOrganizationForServer(nxt.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud app %q has been added", name))

	return nil
}
