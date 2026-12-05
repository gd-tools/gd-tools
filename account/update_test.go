package account

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestUpdateAccountSynchronizesPasswordHash(t *testing.T) {
	const oldPassword = "synthetic-old-password"
	const newPassword = "synthetic-new-password"
	oldHash, err := protocol.Argon2id(oldPassword)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name     string
		password string
	}{
		{"changed password", oldPassword},
		{"existing stale hash", newPassword},
	} {
		t.Run(tt.name, func(t *testing.T) {

			lyt := layout.Test(t.TempDir())
			org := &resource.Organization{
				Layout: lyt,

				Origin: "example.test", MailHost: "mail", WebmailHost: "webmail",

				Domains: []resource.Domain{{DomName: "example.test"}},
				Accounts: []resource.Account{{
					Email: "alice@example.test", Password: tt.password, InitArgon: oldHash,
				}},
			}
			org.Domains[0].Organization = org
			org.Accounts[0].Domain = &org.Domains[0]
			org.Accounts[0].Organization = org

			previous := resource.GetCurrentOrganization()
			resource.SetCurrentOrganization(org)
			t.Cleanup(func() { resource.SetCurrentOrganization(previous) })

			if err := org.SaveOrganization(); err != nil {
				t.Fatal(err)
			}
			var updatedHash string
			for attempt := range 2 {
				cmd := UpdateAccountCommand(lyt)
				cmd.SetArgs([]string{"alice@example.test", "--password", newPassword})
				if err := cmd.Execute(); err != nil {
					t.Fatal(err)
				}
				var saved resource.Organization
				if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &saved); err != nil {
					t.Fatal(err)
				}
				acct := saved.Accounts[0]
				if acct.Password != newPassword || acct.InitArgon == oldHash {
					t.Fatal("password and hash were not synchronized")
				}
				if attempt == 0 {
					updatedHash = acct.InitArgon
					if ok, err := protocol.Argon2idVerify(newPassword, updatedHash); err != nil || !ok {
						t.Fatal("stored hash does not match the new password")
					}
					if exists, err := lyt.Exists("Accounts/alice@example.test.pdf"); err != nil || !exists {
						t.Fatalf("password letter not found: %v", err)
					}
				} else if acct.InitArgon != updatedHash {
					t.Fatal("repeating the update changed the valid hash")
				}
			}
		})
	}
}

func TestUpdateAccountValidatesIdentityBeforeLookup(t *testing.T) {
	org, _ := testAccountOrganization(t)
	err := runAccountCommand(UpdateAccountCommand(org.Layout), "a/b@example.test", "--real-name=Changed")
	requireAccountError(t, err, "invalid email address")
}
