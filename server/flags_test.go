package server

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/transport"
	"github.com/spf13/cobra"
)

func TestServerFlagsSeparateCreationFromUpdates(t *testing.T) {
	org, _ := testServerOrganization(t)
	create, update := CreateServerCommand(org.Layout), UpdateServerCommand(org.Layout)
	for _, name := range []string{"baseline", "swap", "volume"} {
		if create.Flags().Lookup(name) == nil || update.Flags().Lookup(name) != nil {
			t.Errorf("expected --%s only on create", name)
		}
	}
	if got, err := create.Flags().GetString("baseline"); err != nil || got != baseline.DefaultBaseline {
		t.Errorf("baseline default = %q, %v", got, err)
	}
	if got, err := create.Flags().GetInt("tls-port"); err != nil || got != transport.DefaultTLSPort {
		t.Errorf("TLS port default = %d, %v", got, err)
	}
	complete, ok := update.GetFlagCompletionFunc("provider")
	if !ok {
		t.Fatal("missing DNS provider completion")
	}
	if got, directive := complete(update, nil, ""); !slices.Equal(got, []string{"cloudflare", "hetzner", "ionos"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("provider completion = %v, %v", got, directive)
	}
}
