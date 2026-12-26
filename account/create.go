package account

import (
	"fmt"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createAccountDescribe = `Initialize a new email account.

Provide the full email address of the new account.
The domain must already exist in the current organization.
The command saves the account locally and generates a password letter.`

func CreateAccountCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   `account <email>`,
		Short: "Create a new email account",
		Long:  createAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createAccountRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	RealName.StringAdd(cmd, "")
	Recovery.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")
	Aliases.StringAdd(cmd, "")
	IsAdmin.BoolAdd(cmd, false)

	return cmd
}

func createAccountRun(lyt *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	email := args[0]
	if err := protocol.ValidateEmailAddress("account", &email); err != nil {
		return err
	}

	// TODO RegisterAccount() ???

	acct := resource.Account{Email: email}
	dom, _, err := org.FindDomain(acct.DomainName())
	if err != nil {
		return err
	}

	if _, _, err := org.FindAccount(email, true); err == nil {
		return fmt.Errorf("account or alias %q exists already", email)
	}

	now := time.Now().Unix()
	acct.CreatedAt = now
	acct.UpdatedAt = now
	acct.Domain = dom
	acct.Organization = org
	acct.Server = dom.Server
	acct.Layout = lyt

	var createErr error
	ui.Reset()

	RealName.StringCreate(cmd, &acct.RealName, "", &createErr)
	Recovery.StringCreate(cmd, &acct.Recovery, "", &createErr)
	IsAdmin.BoolCreate(cmd, &acct.IsAdmin, &createErr)
	Aliases.StringCreate(cmd, &acct.Aliases, "", &createErr)
	Password.StringCreate(cmd, &acct.Password, protocol.CreatePassphrase(3), &createErr)

	if createErr != nil {
		return createErr
	}

	// TODO sort aliases

	if _, err := acct.EnsurePassword(); err != nil {
		return err
	}

	if err := CreateAccountLetter(lyt, &acct); err != nil {
		return fmt.Errorf("generate password letter: %w", err)
	}
	msg := "generated password letter"
	ui.Record("%s %s", ui.PrefixAction, msg)

	ui.Action(fmt.Sprintf("creating account %q", email))
	ui.Print(ui.String())

	org.Accounts = append(org.Accounts, acct)
	org.SortAccounts()

	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("account %q has been created", acct.Email))

	return nil
}
