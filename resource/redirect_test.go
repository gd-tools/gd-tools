package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadOrganizationLinksRedirects(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	data := []byte(`{
		"origin": "example.test",
		"servers": [{
			"host_name": "mail", "domain_name": "example.test",
			"ssh_port": 22, "tls_port": 4711, "baseline": "noble-001"
		}],
		"redirects": [
			{"host_name": "www", "domain_name": "example.test", "server_fqdn": "mail.example.test", "target": "https://target.example.test"},
			{"host_name": "api", "domain_name": "example.test", "server_fqdn": "mail.example.test", "target": "https://target.example.test/api"}
		]
	}`)
	if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
		t.Fatal(err)
	}
	org, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	rdr, pos, err := org.FindRedirect("api.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Redirects) != 2 || pos != 0 || rdr != &org.Redirects[0] || rdr.Server != org.MailServer || rdr.Organization != org || rdr.Layout != lyt {
		t.Fatal("unexpected redirect order or runtime references")
	}
	saved, err := lyt.ReadFile("organization.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(saved, []byte(`"redirects"`)) != 1 {
		t.Fatal("expected only organization-level redirects after saving")
	}
}

func TestLoadAllRedirectsRejectsUnknownServer(t *testing.T) {
	org := &Organization{Redirects: []Redirect{{AppHeader: AppHeader{
		HostName: "www", DomainName: "example.test", ServerFQDN: "missing.example.test",
	}}}}
	err := org.LoadAllRedirects()
	if err == nil || !strings.Contains(err.Error(), `redirect "www.example.test": could not find server "missing.example.test"`) {
		t.Fatalf("LoadAllRedirects() = %v", err)
	}
}
