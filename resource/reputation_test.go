package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadOrganizationLinksReputations(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	data := []byte(`{
		"origin": "example.test",
		"servers": [{
			"host_name": "mail", "domain_name": "example.test",
			"ssh_port": 22, "tls_port": 4711, "baseline": "noble-001"
		}],
		"reputations": [{"domain":"Z.sender.test."}, {"domain":"a.sender.test"}]
	}`)
	if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
		t.Fatal(err)
	}
	org, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	rep, index, err := org.FindReputation("a.sender.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Reputations) != 2 || org.Reputations[1].Domain != "z.sender.test" || index != 0 ||
		rep != &org.Reputations[0] || rep.Server != org.MailServer || rep.Organization != org || rep.Layout != lyt {
		t.Fatal("unexpected reputation order or runtime references")
	}
	saved, err := lyt.ReadFile("organization.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(saved, []byte(`"reputations"`)) != 1 {
		t.Fatal("expected only organization-level reputations")
	}
}

func TestLoadAllReputationsRejectsInconsistentConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		domains []Reputation
		mail    *Server
		want    string
	}{
		{"missing mail server", []Reputation{{Domain: "sender.test"}}, nil, "no mail server"},
		{"invalid domain", []Reputation{{Domain: ""}}, &Server{}, "invalid reputation domain"},
		{"duplicate", []Reputation{{Domain: "sender.test"}, {Domain: "SENDER.TEST."}}, &Server{}, "duplicate reputation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := &Organization{MailServer: tc.mail, Reputations: tc.domains}
			if err := org.LoadAllReputations(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("LoadAllReputations() = %v, want %q", err, tc.want)
			}
		})
	}
}
