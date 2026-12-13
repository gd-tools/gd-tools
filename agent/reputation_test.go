package agent

import (
	"bytes"
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func TestReputationPrecedence(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	deploy := func(domains ...string) {
		t.Helper()
		req := protocol.Request{RestrictedDomains: append([]string{}, domains...)}
		if err := Dispatch(lyt, &req, &protocol.Response{}); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		data, err := lyt.ReadFile(lyt.DataPath("rspamd", "reputation", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	deploy("GMAIL.COM.", "gmail.com")
	if read(domainMap) != "" || read(accountMap) != "" {
		t.Fatal("new lists must be empty")
	}
	for _, invalid := range []string{
		"gmail.com", "GMAIL.COM", "mail.gmail.com", "a.b.gmail.com.",
		"co.uk", "com", "github.io", "*.test", "^abc.test$", "192.0.2.1",
		"user@example.test", "x.test\r", "x.test\ny.test", "a..test", "-a.test",
	} {
		if err := WhitelistDomain.Add(lyt, invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
	for _, address := range []string{"example.test", "A <a@example.test>", "a@b", "a@x.test\nb@x.test", "#a@x.test"} {
		if err := WhitelistAccount.Add(lyt, address); err != errInvalidEntry {
			t.Errorf("accepted %q", address)
		}
	}
	if err := WhitelistAccount.Add(lyt, "User@Gmail.Com"); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"notgmail.com", "EXAMPLE.ORG.", "news.example.org"} {
		if err := WhitelistDomain.Add(lyt, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := WhitelistAccount.Add(lyt, "user@gmail.com"); err != errDuplicateEntry {
		t.Fatal("duplicate account accepted")
	}
	if err := WhitelistDomain.Add(lyt, " Example.Org "); err != errDuplicateEntry {
		t.Fatal("duplicate domain accepted")
	}
	deploy("example.org")
	rep, err := ReadReputation(lyt)
	if err != nil ||
		!slices.Equal(rep.RestrictedDomains, []string{"example.org"}) ||
		!slices.Equal(rep.WhitelistDomains, []string{"notgmail.com", "example.org", "news.example.org"}) ||
		!slices.Equal(rep.WhitelistAccounts, []string{"user@gmail.com"}) {
		t.Fatalf("unexpected stored reputation: %+v, %v", rep, err)
	}
	if read(domainMap) != "notgmail.com\n" || read(accountMap) != "user@gmail.com\n" {
		t.Fatal("incorrect effective maps")
	}
	if err := WhitelistDomain.Remove(lyt, "NEWS.EXAMPLE.ORG"); err != nil {
		t.Fatal(err)
	}
	deploy()
	if read(domainMap) != "notgmail.com\nexample.org\n" {
		t.Fatal("lifting restriction revived deleted domain or lost retained domain")
	}
	state := read(reputationFile)
	if err := lyt.WriteFile(lyt.DataPath("rspamd", "reputation", domainMap), []byte("stale.test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deploy()
	if read(domainMap) != "notgmail.com\nexample.org\n" || read(reputationFile) != state {
		t.Fatal("derived map became authoritative")
	}
	if err := Dispatch(lyt, &protocol.Request{RestrictedDomains: []string{"*.test"}}, &protocol.Response{}); err == nil || read(reputationFile) != state {
		t.Fatal("invalid restriction changed state")
	}
}

func TestReputationRejectsIncompleteState(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	if err := deployReputation(lyt, []string{"gmail.com"}); err != nil {
		t.Fatal(err)
	}
	state := lyt.DataPath("rspamd", "reputation", reputationFile)
	broken := []byte(`{"restricted_domains":[]}`)
	if err := lyt.WriteFile(state, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := deployReputation(lyt, []string{}); err == nil {
		t.Fatal("replaced damaged state")
	}
	if err := WhitelistDomain.Add(lyt, "example.org"); err == nil {
		t.Fatal("edited damaged state")
	}
	if got, err := lyt.ReadFile(state); err != nil || !bytes.Equal(got, broken) {
		t.Fatal("damaged state overwritten")
	}
}
