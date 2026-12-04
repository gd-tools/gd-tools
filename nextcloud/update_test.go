package nextcloud

import (
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/baseline"
)

func TestUpdateNextcloudPersistsConfiguration(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	org.AppUsers = append(org.AppUsers, app.User{Login: "editor"})
	nxt.UpdatedAt = 1
	nxt.SubDir = "old"
	nxt.Instance = "oc0123456789"
	nxt.Salt = "synthetic-salt"
	nxt.Secret = "synthetic-secret"

	nxt.Version = baseline.DefaultVersion("nextcloud")
	err := executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), testCloud,
		"--admin", "editor", "--language", "de", "--region", "DE", "--provider", "hetzner")
	if err != nil {
		t.Fatal(err)
	}

	stored := readStoredNextclouds(t, org)[0]
	if stored.Admin != "editor" || stored.Version != nxt.Version ||
		stored.Language != "de" || stored.Region != "DE" || stored.Provider != "hetzner" || stored.UpdatedAt <= 1 {
		t.Fatal("unexpected updated configuration")
	}
	if stored.FQDN() != testCloud || stored.ServerFQDN != testHost || stored.SubDir != "old" ||
		stored.Password != "synthetic-db-password" || stored.Instance != "oc0123456789" ||
		stored.Salt != "synthetic-salt" || stored.Secret != "synthetic-secret" {
		t.Fatal("update changed instance or hosting identity")
	}
	if org.CurrentServer != testHost {
		t.Fatalf("current server = %q, want %q", org.CurrentServer, testHost)
	}
}

func TestUpdateNextcloudRejectsInvalidChanges(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	for _, tt := range []struct {
		flag, value, want string
	}{
		{"--admin", "missing", "could not find user"},
		{"--language", "", "language must not be empty"},
	} {
		t.Run(tt.flag+"="+tt.value, func(t *testing.T) {
			requireNextcloudError(t, executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), testCloud, "--region", "DE", tt.flag, tt.value), tt.want)
			if nxt.Region != "" || readStoredNextclouds(t, org)[0].Region != "" {
				t.Fatal("failed update changed the region")
			}
		})
	}
}

func TestUpdateNextcloudUnchangedConfiguration(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Region = "GB"
	nxt.UpdatedAt = 1
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"--region", "GB"}} {
		if err := executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), append([]string{testCloud}, args...)...); err != nil {
			t.Fatal(err)
		}
		if nxt.UpdatedAt != 1 || readStoredNextclouds(t, org)[0].UpdatedAt != 1 {
			t.Fatal("unchanged configuration received a new timestamp")
		}
	}
}

func TestUpdateNextcloudRequiresInstanceFQDN(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	requireNextcloudError(t, executeNextcloudCommand(UpdateNextcloudCommand(org.Layout)), "accepts 1 arg(s)")
	requireNextcloudError(t, executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), "missing.example.test"), "could not find Nextcloud")
}

func TestUpdateNextcloudRejectsSubDirFlag(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	requireNextcloudError(t, executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), "--subdir", "new"), "unknown flag: --subdir")
}

func TestUpdateNextcloudRejectsVersionFlag(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	requireNextcloudError(t, executeNextcloudCommand(UpdateNextcloudCommand(org.Layout), "--version", "31"), "unknown flag: --version")
}
