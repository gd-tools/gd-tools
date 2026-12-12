package account

import (
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showAccountDescribe = `Show the saved settings for an email account.

Provide the full email address.
This also selects the organization's mail server when one is configured.`

func ShowAccountCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account <email>",
		Short: "Show an existing email account",
		Long:  showAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showAccountRun(lyt, cmd, args)
		},
	}

	if org, _ := resource.GetOrganization(true); org != nil {
		cmd.ValidArgsFunction = org.CompleteAccounts
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}

	return cmd
}

func showAccountRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(org.Accounts) == 0 {
		ui.Println("there are no accounts")
		return nil
	}

	if len(args) != 1 {
		panic("missing args[0] in showAccountRun()")
	}
	acct, _, err := org.FindAccount(args[0])
	if err != nil {
		return err
	}
	if org.MailServer != nil {
		if err := org.SaveCurrentServer(org.MailFQDN()); err != nil {
			return err
		}
	}

	ui.Printf("Email:         %s\n", acct.Email)
	ui.Printf("Local part:    %s\n", acct.LocalPart())
	ui.Printf("Domain part:   %s\n", acct.DomainName())
	ui.Printf("Real name:     %s\n", acct.RealName)
	ui.Printf("Recovery:      %s\n", acct.Recovery)
	ui.Printf("Selfcare admin: %t\n", acct.IsAdmin)
	for _, alias := range acct.AliasList() {
		ui.Printf("Alias:         %s\n", alias)
	}
	ui.Printf("Password:      %s\n", ui.Hide(acct.Password))

	return nil
}
