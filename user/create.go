package user

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createUserDescribe = `Initialize a new application user.

Creates the initial configuration for an application user.
All applications with users share the organization wide users.
Does not modify the production server (yet).`

func CreateUserCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   `user <login>`,
		Short: "Create a new organization wide application user",
		Long:  createUserDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createUserRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	First.StringAdd(cmd, "")
	Last.StringAdd(cmd, "")
	Email.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")

	return cmd
}

func createUserRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	login := strings.TrimSpace(args[0])
	if login == "" {
		return fmt.Errorf("no user login provided")
	}

	if _, _, err := org.FindUser(login); err == nil {
		return fmt.Errorf("user with login %q exists already", login)
	}

	now := time.Now().Unix()
	usr := app.User{
		CreatedAt: now,
		UpdatedAt: now,
		Login:     login,
	}

	var createErr error
	ui.Reset()

	First.StringCreate(cmd, &usr.FirstName, "", &createErr)
	Last.StringCreate(cmd, &usr.LastName, "", &createErr)
	Email.StringCreate(cmd, &usr.Email, "", &createErr)
	Password.StringCreate(cmd, &usr.Password, protocol.CreatePassphrase(3), &createErr)

	if createErr != nil {
		return createErr
	}
	if err := validateUniqueEmail(org.AppUsers, usr.Email, -1); err != nil {
		return err
	}

	if usr.FirstName == "" && usr.LastName == "" {
		usr.LastName = usr.Login
	}

	if _, err := usr.EnsurePswdHash(); err != nil {
		return err
	}

	ui.Action(fmt.Sprintf("creating user %q", login))
	ui.Print(ui.String())

	org.AppUsers = append(org.AppUsers, usr)
	sort.Slice(org.AppUsers, func(i, j int) bool {
		return org.AppUsers[i].Login < org.AppUsers[j].Login
	})

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("user %q has been created", usr.Login))

	return nil
}

// validateUniqueEmail compares application user addresses, excluding the user at skipIndex.
func validateUniqueEmail(users []app.User, address string, skipIndex int) error {
	email := strings.TrimSpace(address)
	for index, usr := range users {
		if index != skipIndex && strings.EqualFold(email, strings.TrimSpace(usr.Email)) {
			return fmt.Errorf("user with email %q exists already", address)
		}
	}
	return nil
}
