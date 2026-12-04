package reputation

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),
		Origin: "example.test", MailHost: "mail",
		Servers: []resource.Server{
			{HostName: "mail", DomainName: "example.test"},
			{HostName: "apps", DomainName: "example.test"},
		},
		CurrentServer: "apps.example.test",
	}
	org.MailServer = &org.Servers[0]
	resource.SetCurrentOrganization(org)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func executeReputation(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func storedReputations(t *testing.T, org *resource.Organization) []resource.Reputation {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.Reputations
}

func TestCreateReputationUsesOrganizationMailServer(t *testing.T) {
	org, _ := testOrganization(t)
	for _, name := range []string{"Z.Sender.Test.", "a.sender.test"} {
		if err := executeReputation(CreateReputationCommand(org.Layout), name); err != nil {
			t.Fatal(err)
		}
	}
	stored := storedReputations(t, org)
	if len(stored) != 2 || stored[0].Domain != "a.sender.test" || stored[1].Domain != "z.sender.test" {
		t.Fatalf("unexpected stored reputations: %+v", stored)
	}
	if org.Reputations[0].Server != org.MailServer || org.CurrentServer != org.MailServer.FQDN() {
		t.Fatal("reputation must use the mail server and select it")
	}
	for _, tc := range []struct{ input, want string }{
		{"Z.sender.test", "already exists"},
		{"", "empty"},
	} {
		if err := executeReputation(CreateReputationCommand(org.Layout), tc.input); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("create %q = %v, want %q", tc.input, err, tc.want)
		}
	}

	org.MailServer = nil
	if err := executeReputation(CreateReputationCommand(org.Layout), "new.sender.test"); err == nil || !strings.Contains(err.Error(), "no mail server") {
		t.Errorf("create without mail server = %v", err)
	}
}
