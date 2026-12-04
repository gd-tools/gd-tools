package protocol

import "testing"

func TestNextcloudJSON(t *testing.T) {
	value := Nextcloud{FQDN: "cloud.example.test", Apps: []string{"groupfolders"}, Folders: []string{"Shared"}, Grants: []NextGrant{{Folder: "Shared", Group: "staff"}}}
	assertWireJSON(t, value, &Nextcloud{}, `{"fqdn":"cloud.example.test","apps":["groupfolders"],"folders":["Shared"],"grants":[{"folder":"Shared","group":"staff"}]}`)
}
