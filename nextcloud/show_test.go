package nextcloud

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func TestShowNextcloudListsAndDisplaysInstance(t *testing.T) {
	org, output := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	org.CurrentServer = ""
	nxt.SubDir = "cloud"
	nxt.Admin = "admin"
	nxt.Apps = []string{"calendar"}
	nxt.Folders = []string{"Files"}
	nxt.Grants = []protocol.NextGrant{{Group: "staff", Folder: "Files"}}

	if err := executeNextcloudCommand(ShowNextcloudCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "Nextcloud: "+testCloud+" ("+testHost+")\n" {
		t.Fatalf("list output = %q", got)
	}

	if org.CurrentServer != "" {
		t.Fatal("overview selected a server")
	}

	output.Reset()
	if err := executeNextcloudCommand(ShowNextcloudCommand(org.Layout), testCloud); err != nil {
		t.Fatal(err)
	}
	selected, err := org.Layout.ReadFile(resource.CurrentServerFile)
	if err != nil || string(selected) != testHost+"\n" {
		t.Fatalf("show persisted server %q, %v, want %q", selected, err, testHost)
	}
	for _, want := range []string{
		testCloud, testHost, "Subdirectory:  cloud", "Admin:         admin",
		"App:           calendar", "Folder:        Files", "Grant:         staff -> Files",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("instance output omits %q", want)
		}
	}
	if strings.Contains(output.String(), nxt.Password) {
		t.Fatal("instance output reveals the database password")
	}
	requireNextcloudError(t, executeNextcloudCommand(ShowNextcloudCommand(org.Layout), "unknown.example.test"), "could not find Nextcloud")
}

func TestShowNextcloudIdentityVisibility(t *testing.T) {
	org, output := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Instance = "oc0123456789"
	nxt.Salt = "synthetic-password-salt"
	nxt.Secret = "synthetic-instance-secret"

	for _, tt := range []struct {
		name    string
		args    []string
		visible bool
	}{
		{"masked", []string{testCloud}, false},
		{"visible", []string{testCloud, "--visible"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output.Reset()
			cmd := ShowNextcloudCommand(org.Layout)
			ui.AddUserInterfaceFlags(cmd)
			cmd.SetOut(output)
			cmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
				return ui.Configure(cmd)
			}
			if err := executeNextcloudCommand(cmd, tt.args...); err != nil {
				t.Fatal(err)
			}

			for _, field := range []struct{ label, value string }{
				{"Instance ID:   ", nxt.Instance},
				{"Password salt: ", nxt.Salt},
				{"Secret:        ", nxt.Secret},
			} {
				want := field.value
				if !tt.visible {
					want = "***"
					if strings.Contains(output.String(), field.value) {
						t.Errorf("%s value was exposed", strings.TrimSpace(field.label))
					}
				}
				if !strings.Contains(output.String(), field.label+want+"\n") {
					t.Errorf("%s has unexpected output", strings.TrimSpace(field.label))
				}
			}
		})
	}
}
