package server

import (
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
)

func TestUpdateServerUsesExplicitDeploymentTarget(t *testing.T) {
	org, _ := testServerOrganization(t)
	if err := executeServer(UpdateServerCommand(org.Layout), "--backup-hour=5"); err == nil || !strings.Contains(err.Error(), "accepts 1 arg(s)") {
		t.Errorf("update without selection returned %v", err)
	}
	createTestServer(t, org, "mail")
	createTestServer(t, org, "apps")
	if err := org.LoadAllServers(); err != nil {
		t.Fatal(err)
	}
	org.Servers[0].UpdatedAt = 1
	org.CurrentServer = org.MailFQDN()
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	before := storedServers(t, org)

	if err := executeServer(UpdateServerCommand(org.Layout), "apps.example.test", "--backup-hour=3"); err != nil {
		t.Fatal(err)
	}
	if got := storedServers(t, org)[0].UpdatedAt; got != 1 {
		t.Errorf("no-op changed timestamp to %d", got)
	}
	if err := executeServer(UpdateServerCommand(org.Layout), "apps.example.test", "--ipv4=192.0.2.11", "--provider=cloudflare", "--backup-hour=5", "--backup-minute=15", "--ssh-port=2222", "--tls-port=65535"); err != nil {
		t.Fatal(err)
	}
	after := storedServers(t, org)
	if after[0].IPv4Addr != "192.0.2.11" || after[0].Provider != "cloudflare" || after[0].BackupHour != 5 ||
		after[0].BackupMinute != 15 || after[0].UpdatedAt <= 1 {
		t.Error("selected deployment target did not receive the requested changes")
	}
	if after[0].BaselineName != before[0].BaselineName || after[0].Transport != before[0].Transport ||
		after[0].AppsPort != before[0].AppsPort || org.Provider != "ionos" {
		t.Error("update changed deployment identity or organization defaults")
	}
	if rules := org.Servers[0].FireRules; !slices.Contains(rules, "2222/tcp") || !slices.Contains(rules, "65535/tcp") || slices.Contains(rules, "22/tcp") {
		t.Errorf("updated firewall rules = %v", rules)
	}
	if len(after[0].FireRules) != 0 {
		t.Error("derived firewall rules were persisted")
	}
	if after[1].UpdatedAt != before[1].UpdatedAt || after[1].Provider != before[1].Provider {
		t.Error("update changed the mail server")
	}
}

func TestUpdateServerRejectsInvalidPortsWithoutChangingTarget(t *testing.T) {
	org, _ := testServerOrganization(t)
	createTestServer(t, org, "mail")
	if err := org.LoadAllServers(); err != nil {
		t.Fatal(err)
	}
	before := org.Servers[0]
	for _, flag := range []string{"--ssh-port=-1", "--tls-port=65536"} {
		err := executeServer(UpdateServerCommand(org.Layout), org.MailFQDN(), "--ipv4=192.0.2.10", flag)
		if err == nil || !strings.Contains(err.Error(), "must be between 1 and 65535") {
			t.Errorf("%s returned %v", flag, err)
		}
	}
	for _, got := range []resource.Server{org.Servers[0], storedServers(t, org)[0]} {
		if got.IPv4Addr != before.IPv4Addr || got.SSHPort != before.SSHPort ||
			got.TLSPort != before.TLSPort || got.UpdatedAt != before.UpdatedAt {
			t.Fatal("invalid update changed the server")
		}
	}
}
