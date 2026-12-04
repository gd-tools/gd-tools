package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestCurrentServerUsesLocalFile(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := Organization{
		Layout: lyt,
		Servers: []Server{
			{HostName: "old", DomainName: "example.test", UpdatedAt: 5, SSHPort: 22, TLSPort: 4711, BaselineName: "noble-001"},
			{HostName: "second", DomainName: "example.test", CreatedAt: 10, SSHPort: 22, TLSPort: 4711, BaselineName: "noble-001"},
			{HostName: "apps", DomainName: "example.test", UpdatedAt: 10, SSHPort: 22, TLSPort: 4711, BaselineName: "noble-001"},
		},
	}
	// Normalize a newly created organization before comparing its JSON.
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	loaded, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	const latest = "apps.example.test"
	if loaded.CurrentServer != latest || loaded.HelpFQDN != latest {
		t.Fatalf("initial server = %q, want %q", loaded.CurrentServer, latest)
	}
	selected, err := lyt.ReadFile(CurrentServerFile)
	if err != nil || string(selected) != latest+"\n" {
		t.Fatalf("initial local selection = %q, %v", selected, err)
	}
	original, err := lyt.ReadFile(OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(original), `"current_server"`) {
		t.Fatal("server selection leaked into organization.json")
	}
	const fqdn = "old.example.test"
	if err := loaded.SaveCurrentServer(fqdn); err != nil {
		t.Fatal(err)
	}
	selected, err = lyt.ReadFile(CurrentServerFile)
	if err != nil || string(selected) != fqdn+"\n" {
		t.Fatalf("local selection = %q, %v", selected, err)
	}
	loaded, err = TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := loaded.LoadCurrentServer(); err != nil || got.FQDN() != fqdn {
		t.Fatalf("could not resolve the local selection: %v", err)
	}
	if err := lyt.Remove(CurrentServerFile); err != nil {
		t.Fatal(err)
	}
	loaded, err = TryLoadOrganization(lyt)
	if err != nil || loaded.CurrentServer != latest {
		t.Fatalf("deleted selection should fall back to %q: %v", latest, err)
	}
	selected, err = lyt.ReadFile(CurrentServerFile)
	if err != nil || string(selected) != latest+"\n" {
		t.Fatalf("restored local selection = %q, %v", selected, err)
	}
	after, err := lyt.ReadFile(OrganizationFile)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("local selection changed the organization JSON")
	}
}

func TestOrganizationFileLookupUsesWorkingDirectory(t *testing.T) {

	lyt := layout.Test(t.TempDir())
	const data = `{"origin":"example.test","display_name":"Example","servers":[]}`
	write := func(name, value string) {
		t.Helper()
		if err := lyt.WriteFile(name, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("old-organization.json", data)
	if org, err := TryLoadOrganization(lyt); org != nil || err != nil {
		t.Fatalf("legacy JSON affected organization lookup: org found = %t, error = %v", org != nil, err)
	}

	write(OrganizationFile, data)
	if org, err := TryLoadOrganization(lyt); err != nil || org == nil || org.DisplayName != "Example" {
		t.Fatalf("organization load alongside legacy JSON: %v", err)
	}
}
