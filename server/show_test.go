package server

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestShowServerOverviewAndDetails(t *testing.T) {
	org, out := testServerOrganization(t)
	createTestServer(t, org, "mail")
	createTestServer(t, org, "apps", "--ipv4=192.0.2.10")
	apps := &org.Servers[0]
	apps.CreatedAt = 1
	org.Redirects = []resource.Redirect{{AppHeader: apps.NewAppHeader("redirect", org.Origin)}}
	out.Reset()
	if err := executeServer(ShowServerCommand(org.Layout)); err != nil {
		t.Fatal(err)
	}
	want := "apps.example.test\n Redirect:   redirect.example.test\nmail.example.test\n"
	if got := out.String(); got != want {
		t.Errorf("overview = %q, want %q", got, want)
	}
	out.Reset()
	if err := executeServer(ShowServerCommand(org.Layout), apps.FQDN()); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"Server name:  apps.example.test", "IPv4 address: 192.0.2.10", "CA certificate:", "Backup hour:", "Created at:   1970-01-01T00:00:01Z"} {
		if !strings.Contains(got, want) {
			t.Errorf("details omit %q", want)
		}
	}
	if strings.Contains(got, "BEGIN PRIVATE KEY") || strings.Contains(got, "BEGIN CERTIFICATE") {
		t.Error("details exposed transport credentials")
	}
	apps.CreatedAt = 0
	out.Reset()
	if err := executeServer(ShowServerCommand(org.Layout), apps.FQDN()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Created at:   -\n") {
		t.Error("missing timestamp should be displayed as a dash")
	}
	if err := executeServer(ShowServerCommand(org.Layout), "missing.example.test"); err == nil || !strings.Contains(err.Error(), "could not find server") {
		t.Errorf("show unknown server = %v", err)
	}
}
