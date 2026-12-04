package wordpress

import (
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/spf13/cobra"
)

func TestWordPressCreateFlagOptions(t *testing.T) {
	org, _ := testOrganization(t)
	cmd := CreateWordPressCommand(org.Layout)
	version := cmd.Flags().Lookup(Version.Name)
	if version == nil || version.DefValue != baseline.DefaultVersion("wordpress") || !strings.Contains(version.Usage, "Available versions:") {
		t.Fatal("WordPress version flag omits catalog information")
	}
	complete, ok := cmd.GetFlagCompletionFunc(Server.Name)
	if !ok {
		t.Fatal("no server completion")
	}
	if names, directive := complete(cmd, nil, "oth"); !slices.Equal(names, []string{"other.example.test"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("server completion = %v, %v", names, directive)
	}
}
