package deploy

import (
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
)

func TestOwnCloudComposeRenders(t *testing.T) {
	org := &resource.Organization{
		Origin:   "example.test",
		MailHost: "mail",
		AppUsers: []app.User{{Login: "admin", Email: "admin@example.test", Password: "synthetic-password"}},
	}
	ocl := &resource.OwnCloud{AppHeader: resource.AppHeader{
		Layout: layout.Test(t.TempDir()), Organization: org, Admin: "admin",
		HostName: "cloud", DomainName: org.Origin, Version: "test",
		AppDock: resource.AppDock{Short: "cloud", Port: resource.FirstPort},
	}}
	config := string(render.Parse("owncloud/compose.yaml", ocl))
	for _, want := range []string{`image: owncloud/ocis:test`, `OCIS_ADMIN_PASSWORD: "synthetic-password"`, `NOTIFICATIONS_SMTP_SENDER: "admin@example.test"`} {
		if !strings.Contains(config, want) {
			t.Errorf("Compose configuration omits %q", want)
		}
	}
}
