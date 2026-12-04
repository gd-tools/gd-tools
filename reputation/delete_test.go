package reputation

import (
	"strings"
	"testing"
)

func TestDeleteReputationWithOtherServerSelected(t *testing.T) {
	org, _ := testOrganization(t)
	for _, name := range []string{"first.sender.test", "second.sender.test"} {
		if err := executeReputation(CreateReputationCommand(org.Layout), name); err != nil {
			t.Fatal(err)
		}
	}
	if err := executeReputation(DeleteReputationCommand(org.Layout), "SECOND.Sender.Test."); err != nil {
		t.Fatal(err)
	}
	if stored := storedReputations(t, org); len(stored) != 1 || stored[0].Domain != "first.sender.test" {
		t.Fatalf("unexpected stored reputations: %+v", stored)
	}
	if err := executeReputation(DeleteReputationCommand(org.Layout), "second.sender.test"); err == nil || !strings.Contains(err.Error(), "could not find reputation") {
		t.Errorf("delete unknown domain = %v", err)
	}
}
