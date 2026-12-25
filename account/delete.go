package account

import (
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deleteAccountDescribe = `Remove an email account from the organization

Provide the full email address of the account.
An unknown address is treated as already absent.
Need to deploy email to remove the Postfix mappings and Dovecot login.
The mailbox directory and its contents are preserved.
The primary domain's admin and relay accounts cannot be deleted.`

// DeleteAccountCommand provides the 'delete account' command.
func DeleteAccountCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "account <email>",
		Short: "Delete an existing email account",
		Long:  deleteAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return deleteAccountRun(args[0])
		},
		ValidArgsFunction: org.CompleteAccounts,
	}

	return cmd
}

// deleteAccountRun deletes an existing account from the repository.
func deleteAccountRun(email string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	acct, pos, err := org.FindAccount(email, false)
	if err != nil {
		ui.Verified(fmt.Sprintf("there is no account %q", email))
		return nil
	}

	if dom := acct.Domain; dom.DomainName == org.Origin {
		if email == dom.AdminEmail() {
			return fmt.Errorf("cannot delete primary domain administrator %q", email)
		}
		if email == org.RelayEmail() {
			return fmt.Errorf("cannot delete primary domain relay account %q", email)
		}
	}

	org.Accounts = slices.Delete(org.Accounts, pos, pos+1)
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("account %q has been deleted", email))

	return nil
}
