package user

import (
	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showUserDescribe = `Show application users in the current organization.

Without an argument, list the configured users.
Provide a login to show the saved settings for that user.`

// ShowUserCommand provides the show user command.
func ShowUserCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user [login]",
		Short: "Show an organization wide application users",
		Long:  showUserDescribe,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ShowUserRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAppUsers
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func ShowUserRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for index := range org.AppUsers {
			if index > 0 {
				ui.Printf("\n")
			}
			showUser(&org.AppUsers[index])
		}
		return nil
	}

	usr, _, err := org.FindUser(args[0])
	if err != nil {
		return err
	}
	showUser(usr)

	return nil
}

func showUser(usr *app.User) {
	ui.Printf("Login:       %s\n", usr.Login)
	ui.Printf("First name:  %s\n", ui.Dash(usr.FirstName))
	ui.Printf("Last Name:   %s\n", ui.Dash(usr.LastName))
	ui.Printf("Full name:   %s\n", ui.Dash(usr.FullName()))
	ui.Printf("Email:       %s\n", ui.Dash(usr.Email))
	ui.Printf("Password:    %s\n", ui.Hide(usr.Password))
	ui.Printf("Pswd Hash:   %s\n", usr.PswdHash)
}
