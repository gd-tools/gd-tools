package group

import (
	"fmt"
	"sort"
	"time"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createGroupDescribe = `Initialize a new application group.

Creates the initial configuration for an organization-wide application
group.
All applications share the same organization-wide users and groups.

Due to LDAP requirements, every group must have at least one member.
To remove members from a group, update it with the complete list of
remaining members.

Does not modify the production server (yet).`

func CreateGroupCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group <name> <user> [<user>...]",
		Short: "Create a new organization wide application group",
		Long:  createGroupDescribe,
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createGroupRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppGroups
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func createGroupRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	name := args[0]
	if err := resource.ValidateNotEmpty("group name", &name); err != nil {
		return err
	}
	for _, grp := range org.AppGroups {
		if grp.Name == name {
			return fmt.Errorf("group %q exists already", name)
		}
	}

	var bld protocol.Builder
	for _, login := range args[1:] {
		if _, _, err := org.FindUser(login); err != nil {
			return err
		}
		bld.Ensure(login)
	}

	now := time.Now().Unix()
	grp := app.Group{
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
		Members:   bld.SortedLines(),
	}

	ui.Reset()
	ui.Action(fmt.Sprintf("creating group %q", name))
	ui.Print(ui.String())

	org.AppGroups = append(org.AppGroups, grp)

	sort.Slice(org.AppGroups, func(i, j int) bool {
		return org.AppGroups[i].Name < org.AppGroups[j].Name
	})

	if err := org.SaveOrganization(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("group %q has been created", name))
	return nil
}
