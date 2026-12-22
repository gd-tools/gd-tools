package account

import (
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const showAccountDescribe = `Show the saved settings for an email account.

Provide the full email address.
This also selects the organization's mail server when one is configured.`

func ShowAccountCommand() *cobra.Command {
	org, _ := resource.GetOrganization(false)

	cmd := &cobra.Command{
		Use:   "account <email>",
		Short: "Show an existing email account",
		Long:  showAccountDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return showAccountRun(args[0])
		},
		ValidArgsFunction: org.CompleteAccounts,
	}

	return cmd
}

func showAccountRun(email string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	acct, _, err := org.FindAccount(email, false)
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
	ui.Printf("Mail admin:    %t\n", acct.IsAdmin)
	for _, alias := range acct.AliasList() {
		ui.Printf("Alias:         %s\n", alias)
	}
	ui.Printf("Password:      %s\n", ui.Hide(acct.Password))

	return nil
}
