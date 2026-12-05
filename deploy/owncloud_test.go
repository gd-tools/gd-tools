package deploy

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
)

func TestOwnCloudComposeRenders(t *testing.T) {
	org := &resource.Organization{
		Origin:     "example.test",
		MailHost:   "mail",
		RelayLocal: "relay",
	}
	ocl := &resource.OwnCloud{AdminPassword: "synthetic-password", AppHeader: resource.AppHeader{
		Layout: layout.Test(t.TempDir()), Organization: org,
		HostName: "cloud", DomainName: org.Origin, Version: "test",
		AppDock: resource.AppDock{Short: "cloud", Port: resource.FirstPort},
	}}
	config := string(render.Parse("owncloud/compose.yaml", ocl))
	for _, want := range []string{`image: owncloud/ocis:test`, `GD_TOOLS_ADMIN_PASSWORD: "synthetic-password"`, `NOTIFICATIONS_SMTP_SENDER: "relay@example.test"`} {
		if !strings.Contains(config, want) {
			t.Errorf("Compose configuration omits %q", want)
		}
	}
}
