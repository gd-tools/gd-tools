package nextcloud

import (
	"slices"
	"testing"
)

func TestCreateNextFolder(t *testing.T) {
	org, _ := nextcloudTestOrganization(t)
	nxt := addTestNextcloud(t, org)
	nxt.Folders = []string{"Reports"}
	if err := executeNextcloudCommand(ResourceCommand("create", "folder"), testCloud, "Project Files"); err != nil {
		t.Fatal(err)
	}
	requireNextcloudError(t, executeNextcloudCommand(ResourceCommand("create", "folder"), testCloud, "Project Files"), "already exists")
	if got := readStoredNextclouds(t, org)[0].Folders; !slices.Equal(got, []string{"Project Files", "Reports"}) {
		t.Fatalf("stored folders = %v", got)
	}
}

func TestCreateNextFolderRejectsBlankName(t *testing.T) {
	nextcloudTestOrganization(t)
	for _, name := range []string{"", " \t "} {
		requireNextcloudError(t, executeNextcloudCommand(ResourceCommand("create", "folder"), testCloud, name), "Nextcloud folder name must not be empty")
	}
	requireNextcloudError(t, executeNextcloudCommand(ResourceCommand("create", "folder"), testCloud, "Reports"), "could not find Nextcloud")
}
