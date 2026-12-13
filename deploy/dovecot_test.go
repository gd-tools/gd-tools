package deploy

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestDovecotDomainsRequestBuildsPrivateMailboxFiles(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	dom := resource.Domain{DomName: "example.test", DisplayName: "Example"}
	org := &resource.Organization{
		MailHost: "mail", WebmailHost: "inbox", Language: "en",
		AccountOffset: "-3.5", DomainOffset: "-6",
		Domains: []resource.Domain{dom},
		Accounts: []resource.Account{
			{Email: "pat@example.test", Domain: &dom, InitArgon: "synthetic hash"},
		},
	}
	dom.Organization = org
	org.Domains[0].Organization = org
	dctx := &DeployContext{Layout: lyt, Organization: org}
	req, err := dovecotDomainsRequest(dctx)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(req.Credentials, []protocol.Credential{{Email: "pat@example.test", Value: "synthetic hash"}}) {
		t.Fatal("request has unexpected credentials")
	}
	sieveDir := lyt.MailboxesPath("example.test", "pat", "sieve")
	if !slices.ContainsFunc(req.Directories, func(dir protocol.Directory) bool {
		return dir.Path == sieveDir && dir.DirMode == 0o700 && dir.FileMode == 0o600 && dir.User == "vmail" && dir.Group == "vmail"
	}) {
		t.Error("missing private Sieve directory")
	}

	for _, name := range []string{"main.sieve", "spam.sieve"} {
		if !slices.ContainsFunc(req.Files, func(file protocol.File) bool {
			return file.Path == filepath.Join(sieveDir, name) && file.Task == protocol.FileTaskWrite &&
				file.Mode == 0o600 && file.User == "vmail" && file.Group == "vmail" &&
				file.Service == lyt.LibStatePath("dovecot") && len(file.Content) > 0
		}) {
			t.Errorf("missing private Sieve file %s and its service marker", name)
		}
	}

	infoPath := lyt.MailboxesPath("example.test", protocol.DomainInfoName)
	index := slices.IndexFunc(req.Files, func(file protocol.File) bool { return file.Path == infoPath })
	if index < 0 {
		t.Fatal("missing domain information file")
	}
	infoFile := req.Files[index]
	if infoFile.Task != protocol.FileTaskWrite || infoFile.Mode != 0o600 || infoFile.User != "vmail" || infoFile.Group != "vmail" ||
		infoFile.Service != "gd-mail-example.test.service" {
		t.Error("unexpected domain information permissions")
	}
	var info protocol.DomainInfo
	if err := json.Unmarshal(infoFile.Content, &info); err != nil {
		t.Fatal(err)
	}
	if info.AccountOffset != org.AccountOffset || info.DomainOffset != org.DomainOffset {
		t.Fatal("missing Selfcare score offsets")
	}
	if info.SelfcareHost != "mail.example.test" || info.WebmailFQDN != "inbox.example.test" || info.SelfcarePort != dom.SelfcarePort() || info.DisplayName != "Example" || info.Language != "en" {
		t.Errorf("unexpected domain information: %+v", info)
	}

	org.Domains[0].LogoFile = "missing.png"
	if _, err := dovecotDomainsRequest(dctx); err == nil || !strings.Contains(err.Error(), "missing.png") {
		t.Errorf("missing logo returned %v", err)
	}
}
