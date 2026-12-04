package group

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testGroupOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),

		AppUsers: []app.User{{Login: "alice"}, {Login: "bob"}, {Login: "carol"}},
	}
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	resource.SetCurrentOrganization(org)
	return org, &output
}

func runGroupCommand(cmd *cobra.Command, args ...string) error {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func readStoredGroups(t *testing.T, org *resource.Organization) []app.Group {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.AppGroups
}

func requireGroupError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestCreateGroupPersistsSortedUniqueMembers(t *testing.T) {
	org, _ := testGroupOrganization(t)
	org.AppGroups = []app.Group{{Name: "staff", Members: []string{"alice"}}}
	if err := runGroupCommand(CreateGroupCommand(org.Layout), "editors", "bob", "alice", "bob"); err != nil {
		t.Fatal(err)
	}
	got := readStoredGroups(t, org)
	if len(got) != 2 || got[0].Name != "editors" || got[1].Name != "staff" ||
		!slices.Equal(got[0].Members, []string{"alice", "bob"}) {
		t.Fatalf("unexpected groups: %+v", got)
	}
}

func TestCreateGroupRejectsInvalidInput(t *testing.T) {
	org, _ := testGroupOrganization(t)
	org.AppGroups = []app.Group{{Name: "staff", Members: []string{"alice"}}}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"editors"}, "at least 2 arg"},
		{[]string{" \t", "alice"}, "group name must not be empty"},
		{[]string{"staff", "alice"}, "exists already"},
		{[]string{"editors", "alice", "unknown"}, "could not find user"},
	} {
		requireGroupError(t, runGroupCommand(CreateGroupCommand(org.Layout), tt.args...), tt.want)
	}
	if len(org.AppGroups) != 1 {
		t.Fatal("invalid input created a group")
	}
}
