package group

import (
	"strings"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showGroupDescribe = `Show application groups and their members.

Without an argument, list all groups and their members.
Provide a group name to show its membership.`

// ShowGroupCommand provides the show group command.
func ShowGroupCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group [name]",
		Short: "Show organization wide application groups",
		Long:  showGroupDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ShowGroupRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	return cmd
}

func ShowGroupRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 1 {
		grp, _, err := org.FindGroup(args[0])
		if err != nil {
			return err
		}
		ui.Printf("%s: %s\n", grp.Name, strings.Join(grp.Members, ", "))
		return nil
	}

	width := 0
	for _, grp := range org.AppGroups {
		if size := len(grp.Name); size > width {
			width = size
		}
	}

	for _, grp := range org.AppGroups {
		ui.Printf("%-*s: %s\n", width, grp.Name, strings.Join(grp.Members, ", "))
	}

	return nil
}

func showGroup(grp *app.Group, width int) {
}
