package user

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const updateUserDescribe = `Update an existing application user.

Updates the organization wide application user configuration.
Does not modify the production server (yet).`

func UpdateUserCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user <login>",
		Short: "Update an existing application user",
		Long:  updateUserDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateUserRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppUsers
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	First.StringAdd(cmd, "")
	Last.StringAdd(cmd, "")
	Email.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")

	return cmd
}

func updateUserRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	login := args[0]
	usr, pos, err := org.FindUser(login)
	if err != nil {
		return err
	}

	updated := *usr
	var updateErr error
	ui.Reset()
	changed := false

	First.StringUpdate(cmd, &updated.FirstName, &changed, &updateErr)
	Last.StringUpdate(cmd, &updated.LastName, &changed, &updateErr)
	Email.StringUpdate(cmd, &updated.Email, &changed, &updateErr)
	Password.StringUpdate(cmd, &updated.Password, &changed, &updateErr)

	if updateErr != nil {
		return updateErr
	}

	if !changed {
		ui.Verified(fmt.Sprintf("user %q is not changed", login))
		return nil
	}

	if updated.Email != usr.Email {
		if err := validateUniqueEmail(org.AppUsers, updated.Email, pos); err != nil {
			return err
		}
	}

	if _, err := updated.EnsurePswdHash(); err != nil {
		return err
	}

	ui.Action(fmt.Sprintf("updating user %q", login))
	ui.Print(ui.String())

	updated.UpdatedAt = time.Now().Unix()
	*usr = updated
	if err := org.SaveOrganization(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("user %q has been updated", login))
	return nil
}
