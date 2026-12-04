package redirect

import (
	"strings"
	"testing"
)

func TestShowRedirectListsOrganization(t *testing.T) {
	org, output := redirectTestOrganization(t)
	for _, args := range [][]string{
		{"first", org.Origin, "--target", "target.example.test"},
		{"second", org.Origin, "--target", "target.example.test/path", "--server", org.Servers[1].FQDN()},
	} {
		if err := executeRedirect(CreateRedirectCommand(org.Layout), args...); err != nil {
			t.Fatal(err)
		}
	}
	output.Reset()
	if err := executeRedirect(ShowRedirectCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	want := "Redirect: first.example.test -> https://target.example.test (apps.example.test)\n" +
		"Redirect: second.example.test -> https://target.example.test/path (other.example.test)\n"
	if got := output.String(); got != want {
		t.Errorf("show redirect = %q, want %q", got, want)
	}
	if err := executeRedirect(ShowRedirectCommand(org.Layout), "first.example.test"); err == nil || !strings.Contains(err.Error(), "first.example.test") {
		t.Errorf("expected overview to reject positional arguments, got %v", err)
	}
}
