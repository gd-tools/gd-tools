package app

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestLDAPJSONPreservesDeploymentData(t *testing.T) {
	const data = `{
		"base_dn": "dc=example,dc=test",
		"password": "synthetic-bind-password",
		"users": [{"login": "alice", "email": "alice@example.test", "pswd_hash": "{ARGON2}synthetic-hash"}],
		"groups": [{"name": "editors", "members": ["alice"]}]
	}`
	var config LDAP
	if err := json.Unmarshal([]byte(data), &config); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	var got LDAP
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if got.BaseDN != "dc=example,dc=test" || got.Password != "synthetic-bind-password" ||
		len(got.Users) != 1 || len(got.Groups) != 1 {
		t.Fatal("LDAP data was not preserved")
	}
	usr := got.Users[0]
	grp := got.Groups[0]
	if usr.Login != "alice" || usr.Email != "alice@example.test" || usr.PswdHash != "{ARGON2}synthetic-hash" ||
		usr.Password != "" || grp.Name != "editors" || !slices.Equal(grp.Members, []string{"alice"}) {
		t.Fatal("LDAP user or group data was not preserved")
	}
}
