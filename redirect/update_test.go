package redirect

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestUpdateRedirectPersistsChangesAndKeepsIdentity(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	if err := executeRedirect(CreateRedirectCommand(org.Layout), "www", org.Origin, "--target=old.example.test"); err != nil {
		t.Fatal(err)
	}
	fqdn := org.Redirects[0].FQDN()
	before := org.Redirects[0]
	const target = "https://new.example.test/path?ref=https://ref.example.test"
	if err := executeRedirect(UpdateRedirectCommand(org.Layout), "WWW.Example.Test.", "--target= new.example.test/path?ref=https://ref.example.test ", "--temporary", "--provider=hetzner"); err != nil {
		t.Fatal(err)
	}
	got := storedRedirects(t, org)[0]
	if got.FQDN() != fqdn || got.ServerFQDN != before.ServerFQDN || got.CreatedAt != before.CreatedAt ||
		got.Target != target || !got.Temp || got.Provider != "hetzner" {
		t.Fatalf("unexpected stored redirect: %+v", got)
	}
	persisted, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args      []string
		wantError string
	}{
		{[]string{fqdn, "--target=" + target}, ""},
		{[]string{fqdn, "--target= "}, "target must not be empty"},
		{[]string{fqdn, "--target=ftp://bad.example.test"}, "HTTP or HTTPS"},
		{[]string{"missing.example.test", "--temporary"}, "could not find redirect"},
	} {
		err := executeRedirect(UpdateRedirectCommand(org.Layout), tc.args...)
		if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
			t.Fatalf("update %v returned %v, want %q", tc.args, err, tc.wantError)
		}
		if after, err := org.Layout.ReadFile(resource.OrganizationFile); err != nil || !bytes.Equal(after, persisted) {
			t.Fatalf("unchanged or rejected update rewrote organization.json: %v", err)
		}
	}
	selected, err := org.Layout.ReadFile(resource.CurrentServerFile)
	if err != nil || string(selected) != before.ServerFQDN+"\n" {
		t.Fatalf("wrong hosting server selection %q: %v", selected, err)
	}
}
