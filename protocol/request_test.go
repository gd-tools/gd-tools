package protocol

import (
	"bytes"
	"encoding/json"
	"maps"
	"testing"
)

// assertWireJSON checks the encoded fields and decodes the fixture into the supplied concrete type.
func assertWireJSON(t *testing.T, value, decoded any, fixture string) {
	t.Helper()
	var want map[string]json.RawMessage
	if err := json.Unmarshal([]byte(fixture), &want); err != nil {
		t.Fatal(err)
	}
	check := func(value any) {
		t.Helper()
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if !maps.EqualFunc(got, want, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
			t.Errorf("JSON = %s, want %s", raw, fixture)
		}
	}
	check(value)
	if err := json.Unmarshal([]byte(fixture), decoded); err != nil {
		t.Fatal(err)
	}
	check(decoded)
}

func TestRequestJSON(t *testing.T) {
	req := Request{Hello: "test", Compose: &Compose{Path: "/example", Pull: true, Domain: "example.test"}}
	req.Services.Add("caddy")
	req.Firewall.Add("443/tcp")
	assertWireJSON(t, req, &Request{}, `{
"hello":"test","system":null,"system_user":null,"directories":null,"debian":"","files":null,"downloads":null,
"services":["caddy"],"reload":{"services":null},"compose":{"path":"/example","pull":true,"build":false,"domain":"example.test"},
"firewall":["443/tcp"],"mail_deployment":"","restricted_domains":null,"credentials":null,"nextcloud":null,"own_cloud":null,"word_press":null
}`)
}

func TestMakeFQDNAndLocale(t *testing.T) {
	if MakeFQDN("mail", "example.test") != "mail.example.test" || MakeFQDN("", "example.test") != "example.test" || MakeFQDN("mail", "") != "mail" {
		t.Error("unexpected FQDN composition")
	}
	if MakeLocale("de", "DE") != "de_DE" || MakeLocale("", "DE") != "DE" || MakeLocale("de", "") != "de" {
		t.Error("unexpected locale composition")
	}
}

func TestEmptyRestrictedDomainsRequest(t *testing.T) {
	data, err := json.Marshal(Request{RestrictedDomains: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Request
	if err := json.Unmarshal(data, &decoded); err != nil || decoded.RestrictedDomains == nil || len(decoded.RestrictedDomains) != 0 {
		t.Fatal("explicit empty restrictions must clear the deployed list")
	}
}
