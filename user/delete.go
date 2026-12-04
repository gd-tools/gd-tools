package user

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteUserDescribe = `Remove an application user from the organization configuration.

Provide the user's login.
Remove the user from every group before deleting the user.
This command changes the local configuration.`

func DeleteUserCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user <login>",
		Short: "Delete an organization-wide application user",
		Long:  deleteUserDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteUserRun(args[0])
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppUsers
	}
	return cmd
}

func deleteUserRun(login string) error {
	if err := resource.ValidateNotEmpty("user login", &login); err != nil {
		return err
	}
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}
	_, index, err := org.FindUser(login)
	if err != nil {
		return err
	}
	for _, grp := range org.AppGroups {
		if slices.Contains(grp.Members, login) {
			return fmt.Errorf("cannot delete user %q: still a member of group %q", login, grp.Name)
		}
	}

	org.AppUsers = slices.Delete(org.AppUsers, index, index+1)
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("user %q has been deleted", login))
	return nil
}
