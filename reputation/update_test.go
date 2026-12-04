package reputation

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestUpdateReputationRenamesDomain(t *testing.T) {
	org, _ := testOrganization(t)
	for _, name := range []string{"a.sender.test", "b.sender.test"} {
		if err := executeReputation(CreateReputationCommand(org.Layout), name); err != nil {
			t.Fatal(err)
		}
	}
	org.Reputations[0].CreatedAt = 1
	org.Reputations[0].UpdatedAt = 1
	cmd := UpdateReputationCommand(org.Layout)
	if got, directive := cmd.ValidArgsFunction(cmd, nil, "a."); !slices.Equal(got, []string{"a.sender.test"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("completion = %v, %v", got, directive)
	}
	if got, _ := cmd.ValidArgsFunction(cmd, []string{"a.sender.test"}, ""); len(got) != 0 {
		t.Errorf("unexpected new-domain completions: %v", got)
	}
	for _, tc := range []struct{ old, new, want string }{
		{"unknown.sender.test", "x.sender.test", "could not find reputation"},
		{"a.sender.test", "B.sender.test.", "already exists"},
		{"a.sender.test", "", "empty"},
	} {
		if err := executeReputation(UpdateReputationCommand(org.Layout), tc.old, tc.new); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("update %q to %q = %v, want %q", tc.old, tc.new, err, tc.want)
		}
	}
	if err := executeReputation(UpdateReputationCommand(org.Layout), "a.sender.test", "A.sender.test."); err != nil || org.Reputations[0].UpdatedAt != 1 {
		t.Fatalf("equivalent domain should preserve the update timestamp, error = %v", err)
	}
	if err := executeReputation(UpdateReputationCommand(org.Layout), "a.sender.test", "Z.Sender.Test."); err != nil {
		t.Fatal(err)
	}
	stored := storedReputations(t, org)
	if len(stored) != 2 || stored[0].Domain != "b.sender.test" || stored[1].Domain != "z.sender.test" ||
		stored[1].CreatedAt != 1 || stored[1].UpdatedAt <= 1 {
		t.Fatalf("unexpected stored reputations: %+v", stored)
	}
}
