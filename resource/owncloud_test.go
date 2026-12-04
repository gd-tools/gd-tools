package resource

import (
	"bytes"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadOrganizationLinksOwnCloudToHost(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	data := []byte(`{
		"origin": "example.test",
		"servers": [{
			"host_name": "mail", "domain_name": "example.test",
			"ssh_port": 22, "tls_port": 4711, "baseline": "noble-001"
		}],
		"own_clouds": [{
			"host_name": "cloud", "domain_name": "example.test",
			"server_fqdn": "mail.example.test", "port": 8030, "spaces": ["Files"]
		}]
	}`)
	if _, err := SaveFile(lyt.FS, "organization.json", data); err != nil {
		t.Fatal(err)
	}
	org, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	ocl, _, err := org.FindOwnCloud("cloud.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if ocl.ServerFQDN != "mail.example.test" || ocl.Server != org.MailServer ||
		len(ocl.Spaces) != 1 || ocl.Spaces[0] != "Files" || ocl.Port != 8030 {
		t.Fatal("ownCloud configuration or references are incorrect")
	}
	var registered bool
	for _, dock := range ocl.Server.AppDocks {
		if dock == &ocl.AppDock {
			registered = true
		}
	}
	if !registered {
		t.Fatal("ownCloud port was not registered")
	}

	saved, err := lyt.ReadFile("organization.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(saved, []byte(`"own_clouds"`)) != 1 {
		t.Fatal("expected only the organization-level ownCloud list")
	}
	reloaded, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.OwnClouds) != 1 || reloaded.OwnClouds[0].Server != reloaded.MailServer {
		t.Fatal("ownCloud configuration did not survive reloading")
	}
}
