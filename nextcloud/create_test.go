package nextcloud

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const (
	testCloud = "cloud.example.test"
	testHost  = "apps.example.test"
)

func nextcloudTestOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),

		Origin:        "example.test",
		Language:      "en",
		Region:        "GB",
		HelpFQDN:      testHost,
		CurrentServer: testHost,
		Servers:       []resource.Server{{HostName: "apps", DomainName: "example.test"}},
		AppUsers:      []app.User{{Login: "admin"}},
		AppGroups:     []app.Group{{Name: "staff"}, {Name: "editors"}},
	}
	org.CurrentServer = org.Servers[0].FQDN()
	resource.SetCurrentOrganization(org)
	var output bytes.Buffer
	ui.Default = ui.New(&output, io.Discard)
	return org, &output
}

func addTestNextcloud(t *testing.T, org *resource.Organization) *resource.Nextcloud {
	t.Helper()
	org.Nextclouds = []resource.Nextcloud{{
		AppHeader: org.Servers[0].NewAppHeader("cloud", org.Origin),
		Password:  "synthetic-db-password",
	}}

	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	return &org.Nextclouds[0]
}

func executeNextcloudCommand(cmd *cobra.Command, args ...string) error {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func requireNextcloudError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func readStoredNextclouds(t *testing.T, org *resource.Organization) []resource.Nextcloud {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored.Nextclouds
}

func TestCreateNextcloudPersistsInstanceAndSelectsHost(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	org.Servers = []resource.Server{
		{HostName: "other", DomainName: org.Origin},
		{HostName: "apps", DomainName: org.Origin, AppDocks: []*resource.AppDock{{Port: resource.FirstPort}}},
	}
	org.CurrentServer = org.Servers[0].FQDN()
	err := executeNextcloudCommand(CreateNextcloudCommand(org.Layout), "Cloud", "Example.Test", "--admin", "admin", "--server", testHost)
	if err != nil {
		t.Fatal(err)
	}
	stored := readStoredNextclouds(t, org)
	if len(stored) != 1 {
		t.Fatalf("stored %d instances, want 1", len(stored))
	}
	nxt := stored[0]
	if nxt.FQDN() != testCloud || nxt.ServerFQDN != testHost || nxt.Admin != "admin" ||
		nxt.Port != resource.FirstPort+resource.PortStep || nxt.Version != baseline.DefaultVersion("nextcloud") {
		t.Fatal("stored instance has unexpected identity, host, admin, port or version")
	}
	if !regexp.MustCompile(`^oc[a-z0-9]{10}$`).MatchString(nxt.Instance) ||
		len(nxt.Password) != 20 || len(nxt.Salt) != 32 || len(nxt.Secret) != 64 {
		t.Fatal("stored instance has invalid generated credentials")
	}
	if org.CurrentServer != testHost {
		t.Fatalf("stored server = %q", org.CurrentServer)
	}
}

func TestCreateNextcloudRejectsInvalidConfiguration(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"invalid host", []string{"bad host", "example.test"}, "invalid label"},
		{"unknown admin", []string{"other", "example.test", "--admin", "missing"}, "could not find user"},
		{"unknown version", []string{"other", "example.test", "--admin", "admin", "--version", "missing"}, "could not find release"},
		{"duplicate", []string{"cloud", "example.test", "--admin", "admin"}, "exists already"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			org, _ := nextcloudTestOrganization(t)
			addTestNextcloud(t, org)
			requireNextcloudError(t, executeNextcloudCommand(CreateNextcloudCommand(org.Layout), tt.args...), tt.want)
			if stored := readStoredNextclouds(t, org); len(stored) != 1 || stored[0].FQDN() != testCloud {
				t.Fatal("invalid creation changed the stored instances")
			}
		})
	}
}
