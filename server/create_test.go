package server

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func testServerOrganization(t *testing.T) (*resource.Organization, *bytes.Buffer) {
	t.Helper()

	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	org := &resource.Organization{
		Layout: layout.Test(t.TempDir()),
		Origin: "example.test", MailHost: "mail", WebmailHost: "webmail", Provider: "ionos",
	}
	resource.SetCurrentOrganization(org)
	var out bytes.Buffer
	ui.Default = ui.New(&out, io.Discard)
	return org, &out
}

func executeServer(cmd *cobra.Command, args ...string) error {
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func createTestServer(t *testing.T, org *resource.Organization, host string, flags ...string) {
	t.Helper()
	if err := executeServer(CreateServerCommand(org.Layout), append([]string{host, org.Origin}, flags...)...); err != nil {
		t.Fatal(err)
	}
}

func storedServers(t *testing.T, org *resource.Organization) []resource.Server {
	t.Helper()
	return storedOrganization(t, org).Servers
}

func storedOrganization(t *testing.T, org *resource.Organization) resource.Organization {
	t.Helper()
	var stored resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &stored); err != nil {
		t.Fatal(err)
	}
	return stored
}

func TestCreateServerPersistsDeploymentTargets(t *testing.T) {
	org, _ := testServerOrganization(t)
	createTestServer(t, org, "MAIL", "--ssh-port=2222")
	createTestServer(t, org, "apps", "--volume=synthetic-volume", "--provider=hetzner")
	stored := storedServers(t, org)
	if len(stored) != 2 || stored[0].FQDN() != "apps.example.test" || stored[1].FQDN() != org.MailFQDN() {
		t.Fatal("expected both deployment targets ordered by FQDN")
	}
	apps, mail := stored[0], stored[1]
	if apps.BaselineName != baseline.DefaultBaseline || apps.AppsPort != resource.FirstPort ||
		apps.Provider != "hetzner" || len(apps.FireRules) != 0 {
		t.Error("unexpected application target settings")
	}
	if mail.SSHPort != 2222 || mail.AppsPort != 0 || mail.Provider != org.Provider ||
		len(mail.FireRules) != 0 {
		t.Error("unexpected mail target settings")
	}
	if rules := org.Servers[1].FireRules; !slices.Contains(rules, "2222/tcp") || !slices.Contains(rules, "25/tcp") {
		t.Error("incorrect runtime firewall rules for the mail target")
	}
	if len(apps.Mounts) != 1 || apps.Mounts[0].Backend != "hetzner" ||
		apps.Mounts[0].Volume != "synthetic-volume" || apps.Mounts[0].Path != org.Layout.ToolsPath() || apps.Volume != "" {
		t.Error("unexpected persisted mount")
	}
	if selected, err := org.Layout.ReadFile(resource.CurrentServerFile); err != nil || string(selected) != apps.FQDN()+"\n" {
		t.Errorf("selected server = %q, %v, want %q", selected, err, apps.FQDN())
	}
	pair, err := tls.X509KeyPair([]byte(mail.Transport.AgentCrt), []byte(mail.Transport.AgentKey))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(mail.Transport.CACrt)) {
		t.Fatal("cannot load generated CA")
	}
	if _, err := pair.Leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: mail.FQDN()}); err != nil {
		t.Errorf("agent certificate verification failed: %v", err)
	}
}

func TestCreateServerRejectsInvalidTargets(t *testing.T) {
	org, _ := testServerOrganization(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"apps", org.Origin}, "first for email infrastructure"},
		{[]string{"webmail", org.Origin}, "reserved"},
		{[]string{"bad host", org.Origin}, "invalid label"},
		{[]string{"mail", org.Origin, "--baseline=unknown"}, "baseline"},
		{[]string{"mail", org.Origin, "--ssh-port=0"}, "ssh-port must be between"},
		{[]string{"mail", org.Origin, "--tls-port=65536"}, "tls-port must be between"},
	} {
		err := executeServer(CreateServerCommand(org.Layout), tc.args...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("create %v returned %v, want %q", tc.args, err, tc.want)
		}
	}
	if len(org.Servers) != 0 {
		t.Fatal("invalid input added deployment targets")
	}
	createTestServer(t, org, "mail")
	if err := executeServer(CreateServerCommand(org.Layout), "mail", org.Origin); err == nil || !strings.Contains(err.Error(), "exists already") {
		t.Errorf("duplicate server returned %v", err)
	}
}
