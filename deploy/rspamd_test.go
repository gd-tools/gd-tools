package deploy

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestRspamdWhitelistPreservesRuntimeMaps(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{
		Layout: lyt, Origin: "example.test", MailHost: "mail", DomainOffset: "-3.0",
		AccountOffset: "-6.0",
	}
	srv := &resource.Server{Organization: org, HostName: "mail", DomainName: org.Origin}
	dctx := &DeployContext{Layout: lyt, Server: srv, Organization: org}
	req := rspamdWhitelistRequest(dctx)
	if len(req.Files) != 3 {
		t.Fatalf("got %d Rspamd files, want 3", len(req.Files))
	}
	for i, name := range []string{"whitelist_domain.map", "whitelist_account.map"} {
		file := req.Files[i]
		if file.Path != lyt.DataPath("rspamd", name) || file.Task != protocol.FileTaskTouch || len(file.Content) != 0 || file.Service != "rspamd" {
			t.Errorf("unexpected map: %+v", file)
		}
	}
	content := string(req.Files[2].Content)
	for _, want := range []string{"whitelist_account.map", "whitelist_domain.map", "LOCAL_WHITELIST_ACCOUNT", "LOCAL_WHITELIST_DOMAIN", "score = -6.0;", "score = -3.0;"} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestDeployRspamdRejectsOtherServers(t *testing.T) {
	org := &resource.Organization{MailHost: "mail", Origin: "example.test"}
	dctx := &DeployContext{Organization: org, Server: &resource.Server{HostName: "apps", DomainName: org.Origin}}
	if err := deployRspamdRun(t.Context(), dctx, false); err != ErrOnlyOnMailServer {
		t.Errorf("deployRspamdRun() = %v, want %v", err, ErrOnlyOnMailServer)
	}
}
