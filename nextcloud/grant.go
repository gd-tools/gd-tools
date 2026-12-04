package nextcloud

import (
	"fmt"
	"sort"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createNextGrantDescribe = `Grant a group access to a folder in a Nextcloud instance.

Provide the Nextcloud instance FQDN followed by the folder name and group name.
The folder must be configured for that instance and the group must exist in
the organization.
Each folder and group pair can be added once per instance.

This command saves the grant in the organization configuration.
Run 'gdt deploy nextcloud <fqdn>' to apply the grant on the hosting server.`

func CreateNextGrantCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud:grant <fqdn> <folder> <group>",
		Short: "Grant a group access to a group folder",
		Long:  createNextGrantDescribe,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			if err := resource.ValidateNotEmpty("Nextcloud folder name", &args[1]); err != nil {
				return err
			}
			return resource.ValidateNotEmpty("group name", &args[2])
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextGrantRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}

	return cmd
}

func createNextGrantRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	nxt, _, err := org.FindNextcloud(args[0])
	if err != nil {
		return err
	}

	folder, group := args[1], args[2]

	found := false
	for _, exist := range nxt.Folders {
		if exist == folder {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("Nextcloud folder %q not found", folder)
	}

	found = false
	for _, grp := range org.AppGroups {
		if grp.Name == group {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("group %q not found", group)
	}

	for _, grant := range nxt.Grants {
		if grant.Folder == folder && grant.Group == group {
			return fmt.Errorf("group %q already has access to folder %q", group, folder)
		}
	}

	ui.Reset()
	ui.Action(fmt.Sprintf("granting group %q access to folder %q", group, folder))
	ui.Print(ui.String())

	nxt.Grants = append(nxt.Grants, protocol.NextGrant{
		Folder: folder,
		Group:  group,
	})

	sort.Slice(nxt.Grants, func(i, j int) bool {
		if nxt.Grants[i].Folder != nxt.Grants[j].Folder {
			return nxt.Grants[i].Folder < nxt.Grants[j].Folder
		}
		return nxt.Grants[i].Group < nxt.Grants[j].Group
	})

	if err := org.SaveOrganizationForServer(nxt.ServerFQDN); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("group %q has been granted access to folder %q", group, folder))

	return nil
}
