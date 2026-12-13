package organization

import (
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/cobra"
)

func TestRestrictedDomainCommands(t *testing.T) {
	lyt, out := organizationTestEnvironment(t)
	createTestOrganization(t, lyt)
	var org resource.Organization
	if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &org); err != nil || !slices.Contains(org.RestrictedDomains, "gmail.com") {
		t.Fatal("new organization lacks defaults")
	}
	org.Layout = lyt
	resource.SetCurrentOrganization(&org)
	if err := executeOrganization(CreateRestrictedDomainCommand(), " Example.ORG. "); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"example.org", "*.test", "co.uk", "a.test\nb.test"} {
		if err := executeOrganization(CreateRestrictedDomainCommand(), value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	out.Reset()
	if err := executeOrganization(ShowRestrictedDomainCommand()); err != nil || !strings.Contains(out.String(), "example.org\n") {
		t.Fatal("missing restricted domain")
	}
	del := DeleteRestrictedDomainCommand()
	if got, dir := del.ValidArgsFunction(del, nil, "exa"); !slices.Equal(got, []string{"example.org"}) || dir != cobra.ShellCompDirectiveNoFileComp {
		t.Fatalf("completion: %v, %v", got, dir)
	}
	for range 2 {
		if err := executeOrganization(DeleteRestrictedDomainCommand(), "EXAMPLE.ORG"); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := resource.TryLoadOrganization(lyt)
	if err != nil || slices.Contains(saved.RestrictedDomains, "example.org") || !slices.Contains(saved.RestrictedDomains, "gmail.com") {
		t.Fatal("restriction deletion was not persisted")
	}
}
