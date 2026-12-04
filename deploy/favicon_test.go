package deploy

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
)

func TestSelfcareFaviconDeployment(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	for _, icon := range []struct {
		name          string
		width, height int
	}{{"organization.png", 128, 64}, {"domain.png", 24, 24}} {
		var data bytes.Buffer
		if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, icon.width, icon.height))); err != nil {
			t.Fatal(err)
		}
		if err := lyt.WriteFile(icon.name, data.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const domain = "example.test"
	org := &resource.Organization{MailHost: "mail", WebmailHost: "webmail"}
	org.Domains = []resource.Domain{{Organization: org, DomName: domain, DisplayName: "Example"}}
	dctx := &DeployContext{Layout: lyt, Organization: org}
	for _, tc := range []struct {
		name, organization, domain string
		width, height              int
	}{
		{"unset", "", "", 0, 0},
		{"inherited", "organization.png", "", 64, 32},
		{"override", "organization.png", "domain.png", 24, 24},
		{"cleared", "", "", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org.Favicon, org.Domains[0].Favicon = tc.organization, tc.domain
			req, err := dovecotDomainsRequest(dctx)
			if err != nil {
				t.Fatal(err)
			}
			read := func(name string) int {
				return slices.IndexFunc(req.Files, func(file protocol.File) bool {
					return file.Path == lyt.MailboxesPath(domain, name)
				})
			}
			iconAt, infoAt := read(protocol.DomainFaviconName), read(protocol.DomainInfoName)
			var info protocol.DomainInfo
			if infoAt < 0 {
				t.Fatal("missing domain metadata")
			}
			if err := json.Unmarshal(req.Files[infoAt].Content, &info); err != nil {
				t.Fatal(err)
			}
			if info.HasFavicon != (tc.width != 0) || info.HasFavicon != (iconAt >= 0) {
				t.Fatal("favicon metadata and file differ")
			}
			if iconAt < 0 {
				return
			}
			if iconAt >= infoAt {
				t.Fatal("favicon must be transferred before it is advertised")
			}
			icon, err := png.DecodeConfig(bytes.NewReader(req.Files[iconAt].Content))
			if err != nil || icon.Width != tc.width || icon.Height != tc.height {
				t.Fatalf("unexpected icon dimensions: %v, %v", icon, err)
			}
		})
	}
}
