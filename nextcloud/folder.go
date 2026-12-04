package nextcloud

import (
	"fmt"
	"sort"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createNextFolderDescribe = `Add a group folder to a Nextcloud instance.

Provide the Nextcloud instance FQDN followed by the folder name.
Each folder name can be added once per instance.

This command saves the folder name in the organization configuration.
Run 'gdt deploy nextcloud <fqdn>' to create the folder on the hosting server.`

func CreateNextFolderCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud:folder <fqdn> <name>",
		Short: "Add a Nextcloud group folder",
		Long:  createNextFolderDescribe,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return resource.ValidateNotEmpty("Nextcloud folder name", &args[1])
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextFolderRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

	return cmd
}

func createNextFolderRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}

	name := args[1]

	for _, exist := range nxt.Folders {
		if exist == name {
			return fmt.Errorf("Nextcloud folder %q already exists", name)
		}
	}

	ui.Reset()
	ui.Action(fmt.Sprintf("creating Nextcloud folder %q", name))
	ui.Print(ui.String())

	nxt.Folders = append(nxt.Folders, name)
	sort.Strings(nxt.Folders)

	if err := org.SaveOrganizationForServer(nxt.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud folder %q has been created", name))

	return nil
}
