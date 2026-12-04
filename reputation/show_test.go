package reputation

import "testing"

func TestShowReputations(t *testing.T) {
	org, output := testOrganization(t)
	if err := executeReputation(ShowReputationCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "there are no reputations\n" {
		t.Errorf("empty show output = %q", got)
	}
	if err := executeReputation(CreateReputationCommand(org.Layout), "sender.test"); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := executeReputation(ShowReputationCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "sender.test\n" {
		t.Errorf("show output = %q", got)
	}
}
