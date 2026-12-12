package account

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testAccountOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()), Origin: "example.test", MailHost: "mail", WebmailHost: "webmail",

		Domains: []resource.Domain{{DomName: "example.test"}},
		Servers: []resource.Server{{HostName: "mail", DomainName: "example.test"}},
	}
	org.MailServer = &org.Servers[0]
	org.Domains[0].Organization = org
	org.Domains[0].Server = org.MailServer
	org.Domains[0].Layout = org.Layout
	resource.SetCurrentOrganization(org)

	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func runAccountCommand(cmd *cobra.Command, args ...string) error {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func requireAccountError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestCreateAccountUsesDomainFromAddress(t *testing.T) {
	org, output := testAccountOrganization(t)
	org.Domains = append(org.Domains, resource.Domain{
		DomName: "other.test", Organization: org, Server: org.MailServer, Layout: org.Layout,
	})
	const password = "synthetic-account-password"
	err := runAccountCommand(CreateAccountCommand(org.Layout), "alice@other.test", "--real-name", "Alice Example",
		"--recovery-email", "recovery@external.test", "--aliases", "Help, help, info", "--password", password)
	if err != nil {
		t.Fatal(err)
	}

	var saved resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Accounts) != 1 {
		t.Fatalf("stored %d accounts, want 1", len(saved.Accounts))
	}
	acct := saved.Accounts[0]
	if acct.Email != "alice@other.test" || acct.DomainName() != "other.test" ||
		acct.RealName != "Alice Example" || acct.Recovery != "recovery@external.test" ||
		acct.Aliases != "help,info" {
		t.Fatal("stored account has unexpected fields")
	}
	if org.Accounts[0].Domain != &org.Domains[1] || org.Accounts[0].Server != org.MailServer {
		t.Fatal("account domain or server was not resolved from the address")
	}
	if ok, err := protocol.Argon2idVerify(password, acct.InitArgon); err != nil || !ok {
		t.Fatal("stored Argon2id hash does not match the initial password")
	}
	if strings.Contains(output.String(), password) {
		t.Fatal("creation output contains the password")
	}
	requireAccountError(t, runAccountCommand(CreateAccountCommand(org.Layout), "alice@other.test"), "exists already")
	if len(org.Accounts) != 1 {
		t.Fatal("duplicate creation changed the account list")
	}
}

func TestCreateAccountRejectsInvalidInput(t *testing.T) {
	org, _ := testAccountOrganization(t)
	requireAccountError(t, runAccountCommand(CreateAccountCommand(org.Layout), "alice"), "invalid email address")
	requireAccountError(t, runAccountCommand(CreateAccountCommand(org.Layout), "bad local@example.test"), "invalid email address")
	requireAccountError(t, runAccountCommand(CreateAccountCommand(org.Layout), "alice@missing.test"), "could not find domain")
	requireAccountError(t, runAccountCommand(CreateAccountCommand(org.Layout), "alice@example.test", "--real-name", "Alice Example", "--recovery-email", "invalid"), "invalid email address")
	if len(org.Accounts) != 0 {
		t.Fatal("invalid input created an account")
	}
}

func TestSelfcareAdminCommands(t *testing.T) {
	org, output := testAccountOrganization(t)
	const email = "alice@example.test"
	for _, tc := range []struct {
		cmd  *cobra.Command
		args []string
		want bool
	}{
		{CreateAccountCommand(org.Layout), []string{email, "--real-name", "Alice Example", "--recovery-email", "recovery@example.org", "--is-admin"}, true},
		{UpdateAccountCommand(org.Layout), []string{email, "--real-name", "Alice"}, true},
		{UpdateAccountCommand(org.Layout), []string{email, "--is-admin=false"}, false},
		{UpdateAccountCommand(org.Layout), []string{email, "--is-admin=true"}, true},
	} {
		if err := runAccountCommand(tc.cmd, tc.args...); err != nil {
			t.Fatal(err)
		}
		var saved resource.Organization
		if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &saved); err != nil {
			t.Fatal(err)
		}
		if saved.Accounts[0].IsAdmin != tc.want {
			t.Fatalf("unexpected admin setting for %v", tc.args)
		}
	}
	output.Reset()
	if err := runAccountCommand(ShowAccountCommand(org.Layout), email); err != nil || !strings.Contains(output.String(), "Selfcare admin: true") {
		t.Fatalf("missing admin flag: %v", err)
	}
}
