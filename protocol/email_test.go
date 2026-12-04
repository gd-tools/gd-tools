package protocol

import (
	"net/mail"
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestMailboxAddressAliasesAndPath(t *testing.T) {
	mb := Mailbox{Address: Address{Local: "user", Domain: "example.test"}, RealName: "Müller, Alex", Aliases: " help, , info "}
	if mb.Email() != "user@example.test" || !slices.Equal(mb.AliasList(), []string{"help@example.test", "info@example.test"}) {
		t.Fatal("mailbox address or aliases did not match")
	}
	parsed, err := mail.ParseAddress(mb.FullAddress())
	if err != nil || parsed.Name != mb.RealName || parsed.Address != mb.Email() {
		t.Errorf("FullAddress = %q, %v", mb.FullAddress(), err)
	}
	if result := MakeAddress(mb.FullAddress()); result == nil || *result != mb.Address {
		t.Errorf("MakeAddress returned %+v", result)
	}
	if MakeAddress("invalid") != nil {
		t.Error("invalid email was accepted")
	}
	lyt := layout.Test(t.TempDir())
	if got := mb.VmailPath(lyt, "sieve"); got != lyt.MailboxesPath("example.test", "user", "sieve") {
		t.Errorf("VmailPath = %q", got)
	}
	mb.RealName, mb.Aliases = "", ""
	if mb.FullAddress() != mb.Email() || len(mb.AliasList()) != 0 {
		t.Error("unexpected fallback address or aliases")
	}
}
