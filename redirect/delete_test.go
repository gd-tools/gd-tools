package redirect

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"
)

func TestDeleteRedirectAcrossHostingServers(t *testing.T) {
	org, _ := redirectTestOrganization(t)
	for _, srv := range org.Servers {
		if err := executeRedirect(CreateRedirectCommand(org.Layout), srv.HostName+"-redirect", org.Origin, "--target", "target.example.test", "--server", srv.FQDN()); err != nil {
			t.Fatal(err)
		}
	}

	cmd := DeleteRedirectCommand(org.Layout)
	names, directive := cmd.ValidArgsFunction(cmd, nil, "oth")
	if !slices.Equal(names, []string{"other-redirect.example.test"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("completion = %v, %v", names, directive)
	}

	for range 2 {
		if err := executeRedirect(DeleteRedirectCommand(org.Layout), "OTHER-REDIRECT.Example.Test."); err != nil {
			t.Fatal(err)
		}
		stored := storedRedirects(t, org)
		if len(stored) != 1 || stored[0].FQDN() != "apps-redirect.example.test" {
			t.Fatalf("unexpected redirects after deletion: %+v", stored)
		}
	}
}
