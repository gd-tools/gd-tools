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
		AccountOffset: "-6.0", RestrictedDomains: []string{"gmail.com"},
	}
	srv := &resource.Server{Organization: org, HostName: "mail", DomainName: org.Origin}
	dctx := &DeployContext{Layout: lyt, Server: srv, Organization: org}
	req := rspamdWhitelistRequest(dctx)
	if len(req.Files) != 1 || len(req.RestrictedDomains) != 1 || req.RestrictedDomains[0] != "gmail.com" {
		t.Fatal("expected only restrictions and multimap configuration")
	}
	if req.Files[0].Task != protocol.FileTaskWrite || req.Files[0].Path != lyt.EtcPath("rspamd", "local.d", "multimap.conf") {
		t.Fatal("unexpected multimap task")
	}
	content := string(req.Files[0].Content)
	for _, want := range []string{lyt.DataPath("rspamd", "reputation", "whitelist_account.map"), lyt.DataPath("rspamd", "reputation", "whitelist_domain.map"), "LOCAL_WHITELIST_ACCOUNT", "LOCAL_WHITELIST_DOMAIN", "score = -6.0;", "score = -3.0;"} {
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
