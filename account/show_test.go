package account

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestShowAccountUsesFullEmailAndMasksPassword(t *testing.T) {
	org, output := testAccountOrganization(t)
	const password = "synthetic-initial-password"
	org.Accounts = []resource.Account{
		{Email: "alice@other.test", RealName: "Other Alice"},
		{Email: "alice@example.test", RealName: "Alice Example", Recovery: "alice@other.test", Aliases: "help", Password: password},
	}
	if err := runAccountCommand(ShowAccountCommand(org.Layout), "alice@example.test"); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{"alice@example.test", "Alice Example", "Recovery:      alice@other.test", "help@example.test", "Password:      ***"} {
		if !strings.Contains(got, want) {
			t.Errorf("output omits %q", want)
		}
	}
	if strings.Contains(got, password) || strings.Contains(got, "Other Alice") {
		t.Fatal("output contains a password or details from the other account")
	}
	requireAccountError(t, runAccountCommand(ShowAccountCommand(org.Layout), "missing@example.test"), "could not find account")
}

func TestShowAccountReportsEmptyList(t *testing.T) {
	org, output := testAccountOrganization(t)
	if err := runAccountCommand(ShowAccountCommand(org.Layout), "alice@example.test"); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "there are no accounts\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestShowAccountRequiresExactlyOneEmail(t *testing.T) {
	org, _ := testAccountOrganization(t)
	for _, args := range [][]string{nil, {"alice@example.test", "bob@example.test"}} {
		requireAccountError(t, runAccountCommand(ShowAccountCommand(org.Layout), args...), "accepts 1 arg")
	}
}

func TestShowAccountOmitsAliasLineForEmptyAliases(t *testing.T) {
	org, output := testAccountOrganization(t)
	const email = "alice@example.test"
	org.Accounts = []resource.Account{{Email: email}}

	if err := runAccountCommand(ShowAccountCommand(org.Layout), email); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "Alias:") {
		t.Fatalf("account without aliases displays an alias: %q", output.String())
	}
}
