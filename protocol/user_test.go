package protocol

import "testing"

func TestSystemUserJSON(t *testing.T) {
	value := SystemUser{Name: "vmail", Comment: "Mail", System: true, Shell: "/usr/sbin/nologin", HomeDir: "/example", Groups: []string{"mail"}}
	assertWireJSON(t, value, &SystemUser{}, `{"name":"vmail","comment":"Mail","system":true,"shell":"/usr/sbin/nologin","home_dir":"/example","groups":["mail"]}`)
}

func TestUserIDJSON(t *testing.T) {
	value := UserID{Name: "vmail", UID: "1000", GID: "1001"}
	assertWireJSON(t, value, &UserID{}, `{"name":"vmail","uid":"1000","gid":"1001"}`)
}

func TestRunAsUserJSON(t *testing.T) {
	value := RunAsUser{User: "vmail", Cmd: "example", Path: "/example", Args: []string{"arg"}}
	assertWireJSON(t, value, &RunAsUser{}, `{"user":"vmail","cmd":"example","path":"/example","args":["arg"]}`)
}
