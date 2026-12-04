package deploy

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestRspamdWhitelistUsesOrganizationReputations(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &resource.Organization{
		Layout: lyt, Origin: "example.test", MailHost: "mail", DomainOffset: "-3.0",
		Reputations: []resource.Reputation{{Domain: "a.sender.test"}, {Domain: "z.sender.test"}},
	}
	srv := &resource.Server{Organization: org, HostName: "mail", DomainName: org.Origin}
	dctx := &DeployContext{Layout: lyt, Server: srv, Organization: org}
	req := rspamdWhitelistRequest(dctx)
	if len(req.Files) != 3 {
		t.Fatalf("got %d Rspamd files, want 3", len(req.Files))
	}
	domains := req.Files[0]
	if domains.Path != lyt.DataPath("rspamd", "whitelist_domain.map") ||
		domains.Task != protocol.FileTaskWrite || domains.Service != "rspamd" ||
		string(domains.Content) != "a.sender.test\nz.sender.test\n" {
		t.Errorf("unexpected domain map: %+v", domains)
	}
	if content := string(req.Files[2].Content); !strings.Contains(content, "score = -3.0;") {
		t.Error("multimap does not use the organization domain offset")
	}
	org.Reputations = nil
	if got := rspamdWhitelistRequest(dctx).Files[0]; len(got.Content) != 0 || got.Task != protocol.FileTaskWrite {
		t.Errorf("empty reputation list must write an empty domain map: %+v", got)
	}
}

func TestDeployRspamdRejectsOtherServers(t *testing.T) {
	org := &resource.Organization{MailHost: "mail", Origin: "example.test"}
	dctx := &DeployContext{Organization: org, Server: &resource.Server{HostName: "apps", DomainName: org.Origin}}
	if err := deployRspamdRun(t.Context(), dctx, false); err != ErrOnlyOnMailServer {
		t.Errorf("deployRspamdRun() = %v, want %v", err, ErrOnlyOnMailServer)
	}
}
