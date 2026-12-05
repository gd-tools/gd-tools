package wordpress

import (
	"testing"
)

func TestUpdateWordPressPreservesHostingAndIdentity(t *testing.T) {
	org, _ := testOrganization(t)
	createTestSite(t, org, "--server", org.Servers[1].FQDN())
	before := storedWordPresses(t, org)[0]
	if err := executeWordPress(UpdateWordPressCommand(org.Layout), "missing.example.test", "--provider", "ionos"); err == nil {
		t.Fatalf("unknown instance returned %v", err)
	}
	if org.WordPresses[0].Provider != before.Provider {
		t.Fatal("invalid update modified the in-memory instance")
	}
	if err := executeWordPress(UpdateWordPressCommand(org.Layout), testSite, "--language", "en", "--region", "GB", "--provider", "ionos"); err != nil {
		t.Fatal(err)
	}
	after := storedWordPresses(t, org)[0]
	if after.Locale() != "en_GB" || after.Provider != "ionos" {
		t.Fatal("WordPress update did not persist the changed fields")
	}
	if after.ServerFQDN != before.ServerFQDN || after.Port != before.Port || after.Password != before.Password ||
		after.Salt != before.Salt || after.Version != before.Version || after.FQDN() != before.FQDN() {
		t.Fatal("WordPress update changed the host or instance identity")
	}
}
