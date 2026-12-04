package deploy

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestRedirectSiteIncludesBothPublicDNSNames(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	srv := &resource.Server{HostName: "apps", DomainName: "example.test"}
	redirect := &resource.Redirect{
		AppHeader: resource.AppHeader{HostName: "www", DomainName: "example.test", ServerFQDN: srv.FQDN()},
		Target:    "https://target.example.test/path",
	}
	file := redirectSiteFile(lyt, srv, redirect)
	if len(file.PublicDNS) != 2 || file.PublicDNS[0].Target != srv.FQDN() || file.PublicDNS[1].Name != "example.test" || file.PublicDNS[1].Target != "" {
		t.Fatalf("unexpected public DNS expectations: %+v", file.PublicDNS)
	}
	if file.Path != lyt.CaddySitePath("www.example.test") || file.Task != protocol.FileTaskWrite || file.Service != "caddy" {
		t.Errorf("unexpected Caddy file: %+v", file)
	}
	for _, want := range []string{"www.example.test {", "redir https://example.test{uri} permanent", "\nexample.test {", `redir "https://target.example.test/path" permanent`} {
		if !strings.Contains(string(file.Content), want) {
			t.Errorf("Caddy config omits %q", want)
		}
	}
}

func TestWaitForCaddyDNS(t *testing.T) {
	for _, ready := range []bool{false, true} {
		ctx, cancel := context.WithCancelCause(t.Context())
		calls := 0
		err := waitForCaddyDNS(ctx, func(context.Context) (*protocol.Response, error) {
			calls++
			if ready && calls == 3 {
				return &protocol.Response{}, nil
			}
			return &protocol.Response{DNSPending: "webmail.example.test NXDOMAIN"}, nil
		}, func(context.Context) error {
			if !ready && calls == 3 {
				cancel(context.DeadlineExceeded)
				return context.Cause(ctx)
			}
			return nil
		})
		cancel(nil)
		if calls != 3 || (ready && err != nil) || (!ready && (!errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "NXDOMAIN"))) {
			t.Fatalf("ready = %t, calls = %d, error = %v", ready, calls, err)
		}
	}
}

func TestBaseCaddySitesExcludeWebmailAndRedirects(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	srv := &resource.Server{HostName: "mail", DomainName: "example.test", IPv4Addr: "192.0.2.1", IPv6Addr: "2001:db8::1"}
	org := &resource.Organization{Origin: "example.test", MailHost: "mail", WebmailHost: "webmail", MailServer: srv,
		Redirects: []resource.Redirect{{
			AppHeader: resource.AppHeader{HostName: "go", DomainName: "example.test", ServerFQDN: srv.FQDN()}, Target: "https://target.example.test",
		}}}
	dom := resource.Domain{DomName: org.Origin}
	dom.Organization = org
	dom.Layout = lyt
	org.Domains = []resource.Domain{dom}
	sites := baseCaddySites(&DeployContext{Organization: org, Server: srv, Layout: lyt})
	if len(sites) != 2 || sites[0].Path != lyt.CaddySitePath(dom.DiscoverySiteName()) ||
		sites[1].Path != lyt.CaddySitePath(dom.SelfcareSiteName()) {
		t.Fatalf("unexpected general mail Caddy sites: %v", sites)
	}
	for _, site := range sites {
		if len(site.PublicDNS) == 0 {
			t.Fatalf("no DNS expectations for %s", site.Path)
		}
	}
}
