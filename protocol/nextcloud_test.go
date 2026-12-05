package protocol

import "testing"

func TestNextcloudJSON(t *testing.T) {
	value := Nextcloud{FQDN: "cloud.example.test", Apps: []string{"groupfolders"}, Folders: []string{"Shared"}}
	assertWireJSON(t, value, &Nextcloud{}, `{"fqdn":"cloud.example.test","apps":["groupfolders"],"folders":["Shared"]}`)
}
