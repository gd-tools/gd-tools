package protocol

import "testing"

func TestOwnCloudJSON(t *testing.T) {
	value := OwnCloud{FQDN: "cloud.example.test", Stack: true, Spaces: []string{"Shared"}, Grants: []OwnGrant{{Space: "Shared", User: "alex", Group: "staff"}}}
	assertWireJSON(t, value, &OwnCloud{}, `{"fqdn":"cloud.example.test","stack":true,"spaces":["Shared"],"grants":[{"folder":"Shared","user":"alex","group":"staff"}]}`)
}
