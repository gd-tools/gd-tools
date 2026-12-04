package deploy

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

func TestWordPressDeploymentRendersOrganizationInstance(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	const port = 8030
	version := baseline.DefaultVersion("wordpress")
	org := &resource.Organization{
		Layout:  lyt,
		Servers: []resource.Server{{HostName: "apps", DomainName: "example.test"}},
		WordPresses: []resource.WordPress{{
			AppHeader: resource.AppHeader{
				HostName: "www", DomainName: "example.test", ServerFQDN: "apps.example.test",
				Version: version, AppDock: resource.AppDock{Short: "wpr", Port: port},
			},
			Password: "synthetic-db-password", Salt: "synthetic-salt",
		}},
	}
	if err := org.LoadAllWordPresses(); err != nil {
		t.Fatal(err)
	}
	wpr := &org.WordPresses[0]
	compose := string(render.Parse("wordpress/compose.yaml", wpr))
	for _, want := range []string{
		"image: wordpress:" + version + "-php8.4-apache",
		fmt.Sprintf("127.0.0.1:%d:80", port),
		lyt.DataPath(wpr.FQDN(), "html") + ":/var/www/html",
		lyt.DataPath(wpr.FQDN(), "db") + ":/var/lib/mysql",
		lyt.DataPath(wpr.FQDN(), "ready.php") + ":/etc/gd-tools/ready.php:ro",
		`is_readable("/var/www/html/wp-config.php")`,
		`fsockopen("127.0.0.1", 80`,
		`$$_SERVER['HTTP_X_FORWARDED_PROTO']`,
		"restart: unless-stopped",
		"condition: service_healthy",
	} {
		if !strings.Contains(compose, want) {
			t.Errorf("WordPress Compose configuration omits %q", want)
		}
	}
	caddy := string(render.Parse("wordpress/caddy", wpr))
	for _, want := range []string{"redir https://example.test{uri} permanent", fmt.Sprintf("reverse_proxy 127.0.0.1:%d", port)} {
		if !strings.Contains(caddy, want) {
			t.Errorf("WordPress Caddy configuration omits %q", want)
		}
	}
}

func TestWordPressDNSUsesApplicationApex(t *testing.T) {
	srv := &resource.Server{HostName: "apps", DomainName: "hosting.example.test", IPv4Addr: "192.0.2.1", IPv6Addr: "2001:db8::1"}
	for _, host := range []string{"www", "blog"} {
		t.Run(host, func(t *testing.T) {
			var output bytes.Buffer
			previous := ui.Default
			t.Cleanup(func() { ui.Default = previous })
			ui.Default = ui.New(&output, io.Discard)
			wp := &resource.WordPress{AppHeader: resource.AppHeader{HostName: host, DomainName: "website.example.test"}}
			dctx := &DeployContext{Server: srv, WordPress: wp, SkipDNS: true}
			if err := wordpressDNS(t.Context(), dctx); err != nil {
				t.Fatal(err)
			}
			plan := output.String()
			if !strings.Contains(plan, "(website.example.test) CNAME for "+host+":") ||
				strings.Contains(plan, "(hosting.example.test)") {
				t.Fatalf("unexpected DNS plan: %s", plan)
			}
			for _, kind := range []string{"A", "AAAA"} {
				if got := strings.Contains(plan, "(website.example.test) "+kind+" for @:"); got != (host == "www") {
					t.Errorf("apex %s present = %t for host %s", kind, got, host)
				}
			}
		})
	}
}

func TestWordPressDeploymentHasNoManualStages(t *testing.T) {
	cmd := DeployWordPressCmd(&DeployContext{Layout: layout.Test(t.TempDir())})
	for _, stage := range []string{"1-files", "2-db", "3-stack", "4-caddy"} {
		if cmd.Flags().Lookup(stage) != nil || strings.Contains(cmd.Long, "--"+stage) {
			t.Errorf("obsolete WordPress flag %s is still available", stage)
		}
	}
	if cmd.Flags().Lookup(FlagPull) == nil {
		t.Error("WordPress deployment is missing the pull flag")
	}
}
