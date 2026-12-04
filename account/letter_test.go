package account

import (
	"bytes"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestCreateAccountLetterWritesPrivatePDF(t *testing.T) {
	org, _ := testAccountOrganization(t)
	acct := &resource.Account{
		Email: "alice@example.test", Password: "synthetic-initial-password",
		Organization: org, Domain: &org.Domains[0],
	}
	if err := CreateAccountLetter(org.Layout, acct); err != nil {
		t.Fatal(err)
	}
	const filename = "Accounts/alice@example.test.pdf"
	data, err := org.Layout.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatal("generated letter is not a PDF")
	}
	for _, path := range []struct {
		name string
		mode uint32
	}{{"Accounts", 0o700}, {filename, 0o600}} {
		info, err := org.Layout.Stat(path.name)
		if err != nil {
			t.Fatal(err)
		}
		if got := uint32(info.Mode().Perm()); got != path.mode {
			t.Errorf("%s permissions = %#o, want %#o", path.name, got, path.mode)
		}
	}
}

func TestCreateAccountLetterRejectsMissingPasswordAndInvalidLogo(t *testing.T) {
	org, _ := testAccountOrganization(t)
	acct := &resource.Account{Email: "alice@example.test", Organization: org, Domain: &org.Domains[0]}
	requireAccountError(t, CreateAccountLetter(org.Layout, acct), "has no initial password")

	acct.Password = "synthetic-initial-password"
	org.Domains[0].LogoFile = "logo.txt"
	if err := org.Layout.WriteFile("logo.txt", []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	requireAccountError(t, CreateAccountLetter(org.Layout, acct), "unsupported logo format")
	if exists, err := org.Layout.Exists("Accounts"); err != nil || exists {
		t.Fatalf("invalid input created an Accounts directory: exists = %v, error = %v", exists, err)
	}
}

func TestAccountLetterUsesOrganizationLanguage(t *testing.T) {
	t.Setenv("LC_ALL", "en_US.UTF-8")
	org, _ := testAccountOrganization(t)
	acct := &resource.Account{
		Email: "alice@example.test", Password: "synthetic-initial-password",
		Organization: org, Domain: &org.Domains[0],
	}
	for _, tt := range []struct{ language, htmlLang, heading string }{
		{"de", "de", "Ihre E-Mail-Zugangsdaten"},
		{"en", "en", "Your email account credentials"},
		{"", "de", "Ihre E-Mail-Zugangsdaten"},
	} {
		org.Language = tt.language
		body, err := renderAccountLetter(org.Layout, acct)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`<html lang="` + tt.htmlLang + `">`, tt.heading, acct.Email, acct.Password} {
			if !bytes.Contains(body, []byte(want)) {
				t.Fatalf("letter for %q lacks expected content", tt.language)
			}
		}
	}
}
