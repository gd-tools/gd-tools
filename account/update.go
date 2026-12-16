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

const updateAccountDescribe = `Update the saved configuration of an email account.

Provide the full email address and the flags to change.
The domain administrator must retain Selfcare administration privileges.
When the configuration changes, the command also regenerates the password letter.`

func UpdateAccountCommand(lyt *layout.Layout) *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "account <email>",
		Short: "Update an existing email account",
		Long:  updateAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateAccountRun(lyt, cmd, args)
		},
		ValidArgsFunction: org.CompleteAccounts,
	}

	RealName.StringAdd(cmd, "")
	Recovery.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")
	Aliases.StringAdd(cmd, "")
	IsAdmin.BoolAdd(cmd, false)

	return cmd
}

func updateAccountRun(lyt *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	email := args[0]
	if err := protocol.ValidateEmailAddress("account", &email); err != nil {
		return err
	}

	acct, _, err := org.FindAccount(email)
	if err != nil {
		return err
	}

	var updateErr error
	ui.Reset()
	changed := false

	RealName.StringUpdate(cmd, &acct.RealName, &changed, &updateErr)
	Recovery.StringUpdate(cmd, &acct.Recovery, &changed, &updateErr)
	Password.StringUpdate(cmd, &acct.Password, &changed, &updateErr)
	Aliases.StringUpdate(cmd, &acct.Aliases, &changed, &updateErr)
	IsAdmin.BoolUpdate(cmd, &acct.IsAdmin, &changed)

	if updateErr != nil {
		return updateErr
	}

	if IsAdmin.BoolChanged(cmd) && !acct.IsAdmin {
		dom, _, err := org.FindDomain(acct.DomainName())
		if err != nil {
			return err
		}
		if acct.Email == dom.AdminEmail() {
			return fmt.Errorf("cannot revoke Selfcare administration from domain administrator %q", acct.Email)
		}
	}

	if Password.StringChanged(cmd) {
		if acct.Password == "" {
			return fmt.Errorf("account %q has no initial password", acct.Email)
		}
		hashChanged, err := acct.EnsurePassword()
		if err != nil {
			return fmt.Errorf("ensure password for %q: %w", acct.Email, err)
		}
		changed = changed || hashChanged
	}

	if !changed {
		if err := org.SaveCurrentServer(org.MailFQDN()); err != nil {
			return err
		}
		ui.Verified(fmt.Sprintf("account %q is not changed", acct.Email))
		return nil
	}

	if err := CreateAccountLetter(lyt, acct); err != nil {
		return fmt.Errorf("generate password letter: %w", err)
	}
	msg := "generated password letter"
	ui.Record("%s %s", ui.PrefixAction, msg)

	ui.Action(fmt.Sprintf("updating account %q", acct.Email))
	ui.Print(ui.String())

	acct.UpdatedAt = time.Now().Unix()
	if err := org.SaveOrganization(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("account %q has been updated", acct.Email))

	return nil
}
