package group

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteGroupDescribe = `Remove an application group from the local organization configuration.

An unknown group is treated as already absent.
Groups referenced by grants are protected.
Clean up any deployed resources separately.`

func DeleteGroupCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group <name>",
		Short: "Delete a application group",
		Long:  deleteGroupDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteGroupRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppGroups
	}
	return cmd
}

func deleteGroupRun(name string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	if err := resource.ValidateNotEmpty("group name", &name); err != nil {
		return err
	}
	_, pos, err := org.FindGroup(name)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no group %q", name))
		return nil
	}

	for _, instance := range org.Nextclouds {
		for _, grant := range instance.Grants {
			if grant.Group == name {
				return fmt.Errorf("cannot delete group %q: used by Nextcloud %q", name, instance.FQDN())
			}
		}
	}
	for _, instance := range org.OwnClouds {
		for _, grant := range instance.Grants {
			if grant.Group == name {
				return fmt.Errorf("cannot delete group %q: used by ownCloud %q", name, instance.FQDN())
			}
		}
	}

	org.AppGroups = slices.Delete(org.AppGroups, pos, pos+1)

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("group %q has been deleted", name))
	return nil
}
