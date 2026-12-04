package resource

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestTryLoadOrganizationNormalizesStableConfiguration(t *testing.T) {

	lyt := layout.Test(t.TempDir())
	if got, err := TryLoadOrganization(lyt); got != nil || err != nil {
		t.Fatalf("unselected organization = %v, %v", got, err)
	}

	if _, err := SaveFile(lyt.FS, "example.json", []byte("old file")); err != nil {
		t.Fatal(err)
	}
	if got, err := TryLoadOrganization(lyt); got != nil || err != nil {
		t.Fatalf("legacy filename should be ignored = %v, %v", got, err)
	}
	const path = "organization.json"
	if _, err := SaveFile(lyt.FS, path, []byte(`{"origin":"example.test","display_name":"Example"}`)); err != nil {
		t.Fatal(err)
	}
	org, err := TryLoadOrganization(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if org.Layout != lyt || org.MailFQDN() != "mail.example.test" || org.AdminEmail() != "admin@example.test" ||
		org.AdminPswd == "" || org.RelayPswd == "" || org.AppPassword == "" {
		t.Fatal("missing defaults or runtime links")
	}
	before, err := lyt.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TryLoadOrganization(lyt); err != nil {
		t.Fatal(err)
	}
	after, err := lyt.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("second load changed persisted organization")
	}
}

func TestTryLoadOrganizationRejectsDanglingGroupMember(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	const path = "organization.json"
	original := []byte(`{"origin":"example.test","app_groups":[{"name":"staff","members":["missing"]}]}`)
	if _, err := SaveFile(lyt.FS, path, original); err != nil {
		t.Fatal(err)
	}
	if got, err := TryLoadOrganization(lyt); got != nil || err == nil || !strings.Contains(err.Error(), `invalid user "missing" in group "staff"`) {
		t.Errorf("invalid organization error = %v", err)
	}
	after, err := lyt.ReadFile(path)
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("invalid organization was rewritten")
	}
}

func TestTryLoadOrganizationChecksApplicationPortsPerServer(t *testing.T) {

	lyt := layout.Test(t.TempDir())

	const path = "organization.json"
	const fixture = `{
		"origin": "example.test",
		"servers": [
			{"host_name":"apps","domain_name":"example.test","baseline":"noble-001","ssh_port":22,"tls_port":5320,"apps_port":8010},
			{"host_name":"other","domain_name":"example.test","baseline":"noble-001","ssh_port":22,"tls_port":5320,"apps_port":8010}
		],
		"nextclouds": [{"host_name":"cloud","domain_name":"example.test","server_fqdn":"apps.example.test","port":8050}],
		"own_clouds": [{"host_name":"storage","domain_name":"example.test","server_fqdn":"other.example.test","port":8050}]
	}`
	collision := strings.Replace(fixture, `"server_fqdn":"other.example.test"`, `"server_fqdn":"apps.example.test"`, 1)
	if _, err := SaveFile(lyt.FS, path, []byte(collision)); err != nil {
		t.Fatal(err)
	}
	if _, err := TryLoadOrganization(lyt); err == nil || !strings.Contains(err.Error(), `server "apps.example.test" has duplicate application port 8050`) {
		t.Errorf("port collision = %v", err)
	}
	data, err := lyt.ReadFile(path)
	if err != nil || string(data) != collision {
		t.Fatal("organization was rewritten despite a port collision")
	}
	if _, err := SaveFile(lyt.FS, path, []byte(fixture)); err != nil {
		t.Fatal(err)
	}
	if _, err := TryLoadOrganization(lyt); err != nil {
		t.Errorf("ports on separate servers should be accepted: %v", err)
	}
}
