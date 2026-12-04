package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadOrganizationLinksWordPressToHostingServer(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	data := []byte(`{
		"origin": "example.test",
		"servers": [{
			"host_name": "mail", "domain_name": "example.test", "ssh_port": 22, "tls_port": 4711,
			"baseline": "noble-001"
		}],
		"word_presses": [{
			"host_name": "blog", "domain_name": "example.test", "server_fqdn": "mail.example.test",
			"version": "` + baseline.DefaultVersion("wordpress") + `", "port": 8030
		}]
	}`)
	if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
		t.Fatal(err)
	}
	org, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	wpr, _, err := org.FindWordPress("blog.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(org.WordPresses) != 1 || wpr.Server != org.MailServer || wpr.Layout != lyt || wpr.Organization != org {
		t.Fatal("WordPress runtime references are inconsistent")
	}
	if len(wpr.Server.AppDocks) != 1 || wpr.Server.AppDocks[0] != &wpr.AppDock {
		t.Fatal("WordPress port was not registered on its hosting server")
	}
	saved, err := lyt.ReadFile("organization.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(saved, []byte(`"word_presses"`)) != 1 {
		t.Fatal("expected only organization-level WordPress resources")
	}
}

func TestLoadAllWordPressesRejectsInvalidReferences(t *testing.T) {
	for _, tc := range []struct{ version, want string }{
		{"unknown", "could not find release"},
		{baseline.DefaultVersion("wordpress"), "could not find server"},
	} {
		org := &Organization{WordPresses: []WordPress{{AppHeader: AppHeader{
			HostName: "blog", DomainName: "example.test", ServerFQDN: "missing.example.test", Version: tc.version,
		}}}}
		if err := org.LoadAllWordPresses(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("LoadAllWordPresses() = %v, want %q", err, tc.want)
		}
	}
}
