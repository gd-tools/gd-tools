package wordpress

import (
	"strings"
	"testing"
)

func TestUpdateWordPressPreservesHostingAndIdentity(t *testing.T) {
	org, _ := testOrganization(t)
	createTestSite(t, org, "--server", org.Servers[1].FQDN())
	before := storedWordPresses(t, org)[0]
	if err := executeWordPress(UpdateWordPressCommand(org.Layout), testSite, "--admin", "missing", "--provider", "ionos"); err == nil || !strings.Contains(err.Error(), "could not find user") {
		t.Fatalf("invalid admin returned %v", err)
	}
	if org.WordPresses[0].Provider != before.Provider {
		t.Fatal("invalid update modified the in-memory instance")
	}
	if err := executeWordPress(UpdateWordPressCommand(org.Layout), testSite, "--admin", "editor", "--language", "en", "--region", "GB", "--provider", "ionos"); err != nil {
		t.Fatal(err)
	}
	after := storedWordPresses(t, org)[0]
	if after.Admin != "editor" || after.Locale() != "en_GB" || after.Provider != "ionos" {
		t.Fatal("WordPress update did not persist the changed fields")
	}
	if after.ServerFQDN != before.ServerFQDN || after.Port != before.Port || after.Password != before.Password ||
		after.Salt != before.Salt || after.Version != before.Version || after.FQDN() != before.FQDN() {
		t.Fatal("WordPress update changed the host or instance identity")
	}
}
