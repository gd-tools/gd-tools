package organization

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/cobra"
)

func TestOrganizationFlagDefaultsAndValidation(t *testing.T) {
	lyt, _ := organizationTestEnvironment(t)
	create := CreateOrganizationCommand(lyt)
	update := UpdateOrganizationCommand(lyt)
	for _, name := range []string{"origin", "admin-local", "relay-local", "mail-host", "webmail-host"} {
		if create.Flags().Lookup(name) == nil || update.Flags().Lookup(name) != nil {
			t.Errorf("expected --%s only on create", name)
		}
	}
	complete, ok := create.GetFlagCompletionFunc("provider")
	if !ok {
		t.Fatal("missing DNS provider completion")
	}
	if got, directive := complete(create, nil, ""); !slices.Equal(got, []string{"cloudflare", "hetzner", "ionos"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("provider completion = %v, %v", got, directive)
	}
	for _, input := range []string{" \t", protocol.DefaultOrganization, protocol.DefaultOrigin} {
		if err := validateBasics("name", &input); err == nil {
			t.Errorf("accepted invalid value %q", input)
		}
	}
}
