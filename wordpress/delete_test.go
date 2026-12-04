package wordpress

import (
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestDeleteWordPressClearsSelection(t *testing.T) {
	org, _ := testOrganization(t)
	createTestSite(t, org)
	org.WordPresses = append(org.WordPresses, resource.WordPress{AppHeader: org.Servers[1].NewAppHeader("other-site", org.Origin)})
	for range 2 {
		if err := executeWordPress(DeleteWordPressCommand(org.Layout), "BLOG.Example.Test."); err != nil {
			t.Fatal(err)
		}
	}
	if stored := storedWordPresses(t, org); len(stored) != 1 || stored[0].FQDN() != "other-site.example.test" {
		t.Fatal("deletion should retain the other WordPress instance")
	}
	if org.CurrentServer != org.Servers[0].FQDN() {
		t.Errorf("unexpected selection after deletion: %q", org.CurrentServer)
	}
}
