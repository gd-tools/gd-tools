package nextcloud

import (
	"slices"
	"testing"
)

func TestCreateNextApp(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Apps = []string{"notes"}
	if err := executeNextcloudCommand(CreateNextAppCommand(org.Layout), testCloud, "calendar"); err != nil {
		t.Fatal(err)
	}
	requireNextcloudError(t, executeNextcloudCommand(CreateNextAppCommand(org.Layout), testCloud, "calendar"), "already exists")
	if got := readStoredNextclouds(t, org)[0].Apps; !slices.Equal(got, []string{"calendar", "notes"}) {
		t.Fatalf("stored apps = %v", got)
	}
}

func TestCreateNextAppRejectsBlankID(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	for _, id := range []string{"", " \t "} {
		requireNextcloudError(t, executeNextcloudCommand(CreateNextAppCommand(org.Layout), testCloud, id), "Nextcloud app ID must not be empty")
	}
	requireNextcloudError(t, executeNextcloudCommand(CreateNextAppCommand(org.Layout), testCloud, "calendar"), "could not find Nextcloud")
}
