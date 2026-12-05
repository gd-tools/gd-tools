package resource

import (
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
)

func TestAccountEnsurePasswordUpdatesHashOnlyWhenNeeded(t *testing.T) {
	acct := Account{Password: "synthetic-initial-password"}
	if changed, err := acct.EnsurePassword(); err != nil || !changed {
		t.Fatalf("initial hash = %t, %v", changed, err)
	}
	initial := acct.InitArgon
	if changed, err := acct.EnsurePassword(); err != nil || changed || acct.InitArgon != initial {
		t.Fatalf("unchanged hash = %t, %v", changed, err)
	}
	acct.Password = "synthetic-changed-password"
	if changed, err := acct.EnsurePassword(); err != nil || !changed || acct.InitArgon == initial {
		t.Fatalf("password update = %t, %v", changed, err)
	}
	if ok, err := protocol.Argon2idVerify(acct.Password, acct.InitArgon); err != nil || !ok {
		t.Fatalf("verification = %t, %v", ok, err)
	}
}

func TestValidateAccountEmailPreservesIdentityAndRejectsUnsafePaths(t *testing.T) {
	for _, email := range []string{"Alice@example.test", "alice+tag@example.test"} {
		if err := ValidateAccountEmail(email); err != nil {
			t.Errorf("valid email %q: %v", email, err)
		}
	}
	for _, email := range []string{"", " Alice@example.test", "Alice <alice@example.test>", "a/b@example.test", "..@example.test", "alice@localhost"} {
		if err := ValidateAccountEmail(email); err == nil {
			t.Errorf("accepted invalid mailbox identity %q", email)
		}
	}
	acct := Account{Email: "Alice+tag@example.test"}
	if acct.LocalPart() != "Alice+tag" || acct.DomainName() != "example.test" {
		t.Fatal("derived address changed the identity")
	}
}
