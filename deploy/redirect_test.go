package deploy

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/agent"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

func TestRedirectDNSUsesResourceDomain(t *testing.T) {
	previous := ui.Default
	t.Cleanup(func() { ui.Default = previous })
	srv := &resource.Server{HostName: "apps", DomainName: "hosting.example.test", IPv4Addr: "192.0.2.1", IPv6Addr: "2001:db8::1"}
	for _, host := range []string{"www", "go"} {
		t.Run(host, func(t *testing.T) {
			var output bytes.Buffer
			ui.Default = ui.New(&output, io.Discard)
			rdr := &resource.Redirect{AppHeader: resource.AppHeader{HostName: host, DomainName: "website.example.test"}}
			if err := redirectDNS(t.Context(), &DeployContext{Server: srv, Redirect: rdr, SkipDNS: true}); err != nil {
				t.Fatal(err)
			}
			plan := output.String()
			if !strings.Contains(plan, "(website.example.test) CNAME for "+host+":") ||
				!strings.Contains(plan, srv.FQDN()) || strings.Contains(plan, "(hosting.example.test)") {
				t.Fatalf("unexpected redirect DNS plan: %s", plan)
			}
			for _, kind := range []string{"A", "AAAA"} {
				if got := strings.Contains(plan, "(website.example.test) "+kind+" for @:"); got != (host == "www") {
					t.Errorf("apex %s present = %t for host %s", kind, got, host)
				}
			}
		})
	}
}

func TestDeployRedirectDryRunResolvesHostWithoutChangingSelection(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{Layout: lyt, Origin: "example.test", Domains: []resource.Domain{{DomName: "example.test"}},
		Servers:       []resource.Server{{HostName: "apps", DomainName: "hosting.test"}},
		CurrentServer: "previous.example.test",
	}
	srv := &org.Servers[0]
	rdr := resource.Redirect{AppHeader: resource.AppHeader{
		HostName: "www", DomainName: org.Origin, Server: srv, ServerFQDN: srv.FQDN(),
		Provider: "invalid-test-provider",
	}}
	org.Redirects = []resource.Redirect{rdr}
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	resource.SetCurrentOrganization(org)

	cmd := DeployCommand(lyt)
	ui.AddUserInterfaceFlags(cmd)
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs([]string{"redirect", "WWW.EXAMPLE.TEST.", "--dry"})
	if err := cmd.ExecuteContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"deploying to server " + srv.FQDN(), "deploying redirect " + rdr.FQDN()} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("dry run omits %q", want)
		}
	}
	if exists, err := lyt.Exists(resource.CurrentServerFile); err != nil || exists || org.CurrentServer != "previous.example.test" {
		t.Fatalf("dry run changed server selection: %v", err)
	}
}

func TestRedirectSiteUsesExistingProtocolAndAgent(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	rdr := resource.Redirect{
		AppHeader: resource.AppHeader{HostName: "go", DomainName: "example.test"},
		Target:    "https://target.example.test/path", Temp: true,
	}
	want := redirectSiteFile(lyt, &resource.Server{HostName: "apps", DomainName: "example.test"}, &rdr)
	var request protocol.Request
	request.AddFile(want)
	var wire bytes.Buffer
	if err := protocol.EncodeMessage(&wire, &request); err != nil {
		t.Fatal(err)
	}
	var decoded protocol.Request
	if _, err := protocol.DecodeMessage(&wire, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := agent.Dispatch(lyt, &decoded, &protocol.Response{}); err == nil {
		t.Fatal("agent accepted a Caddy site outside the activation request")
	}
	content := decoded.Files[0].Content
	if !bytes.Equal(content, want.Content) ||
		!strings.Contains(string(content), "go.example.test {") ||
		!strings.Contains(string(content), `redir "https://target.example.test/path" temporary`) {
		t.Fatalf("unexpected redirect site %q", content)
	}
}
