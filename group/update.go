package group

import (
	"fmt"
	"slices"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateGroupDescribe = `Replace the membership of an organization-wide application group.

Provide the complete list of users who should remain in the group.
At least one member is required.`

func UpdateGroupCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group <name> <user> [<user>...]",
		Short: "Update an organization wide application group",
		Long:  updateGroupDescribe,
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateGroupRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppGroups
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func updateGroupRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	name := args[0]
	grp, _, err := org.FindGroup(name)
	if err != nil {
		return err
	}

	var bld protocol.Builder
	for _, login := range args[1:] {
		if _, _, err := org.FindUser(login); err != nil {
			return err
		}
		bld.Ensure(login)
	}
	members := bld.SortedLines()
	if slices.Equal(grp.Members, members) {
		ui.Verified(fmt.Sprintf("group %q is not changed", name))
		return nil
	}
	grp.Members = members

	ui.Reset()
	ui.Action(fmt.Sprintf("updating group %q", name))
	ui.Print(ui.String())

	grp.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("group %q has been updated", name))
	return nil
}
