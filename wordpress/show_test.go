package wordpress

import (
	"strings"
	"testing"
)

func TestShowWordPressOverviewAndDetails(t *testing.T) {
	org, out := testOrganization(t)
	createTestSite(t, org, "--password", "test-db-secret", "--salt", "test-salt")
	out.Reset()
	if err := executeWordPress(ShowWordPressCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "WordPress: blog.example.test (apps.example.test)\n" {
		t.Errorf("show overview = %q", got)
	}
	out.Reset()
	if err := executeWordPress(ShowWordPressCommand(org.Layout), testSite); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{testSite, "apps.example.test", "Version:", "Admin:"} {
		if !strings.Contains(out.String(), label) {
			t.Errorf("show details omit %q", label)
		}
	}
	if strings.Contains(out.String(), "test-db-secret") || strings.Contains(out.String(), "test-salt") {
		t.Error("show details exposed a secret")
	}
}
