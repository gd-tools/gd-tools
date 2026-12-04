package account

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteAccountDescribe = `Remove an email account from the local organization configuration.

Provide the full email address of the account.
An unknown address is treated as already absent.`

// DeleteAccountCommand provides the 'delete account' command.
func DeleteAccountCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account <email>",
		Short: "Delete an existing email account",
		Long:  deleteAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deleteAccountRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAccounts
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

// deleteAccountRun deletes an existing account from the repository.
func deleteAccountRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	email := args[0]
	_, pos, err := org.FindAccount(email)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no account %q", email))
		return nil
	}

	org.Accounts = slices.Delete(org.Accounts, pos, pos+1)

	// TODO create backup with timestamp

	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("account %q has been deleted", email))

	return nil
}
