package resource

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/layout"
)

func TestLoadAllNextcloudsResolvesHostingServerAndDock(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	org := &Organization{Layout: lyt, Servers: []Server{{HostName: "apps", DomainName: "example.test"}, {HostName: "other", DomainName: "example.test"}},
		Nextclouds: []Nextcloud{{AppHeader: AppHeader{HostName: "cloud", DomainName: "example.test", ServerFQDN: "other.example.test",
			Version: baseline.DefaultVersion("nextcloud"), AppDock: AppDock{Port: FirstPort}}}}}
	if err := org.LoadAllNextclouds(); err != nil {
		t.Fatal(err)
	}
	cloud, idx, err := org.FindNextcloud("cloud.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if idx != 0 || cloud != &org.Nextclouds[0] || cloud.Server != &org.Servers[1] || cloud.Organization != org || cloud.Layout != lyt {
		t.Fatal("incorrect runtime links")
	}
	if len(org.Servers[0].AppDocks) != 0 || len(cloud.Server.AppDocks) != 1 || cloud.Server.AppDocks[0] != &cloud.AppDock {
		t.Fatal("Nextcloud dock registered on wrong server")
	}
}

func TestLoadAllNextcloudsRejectsUnknownHostOrVersion(t *testing.T) {
	for _, tc := range []struct{ version, want string }{
		{"unknown", "could not find release"},
		{baseline.DefaultVersion("nextcloud"), "could not find server"},
	} {
		org := &Organization{Nextclouds: []Nextcloud{{AppHeader: AppHeader{HostName: "cloud", DomainName: "example.test", ServerFQDN: "missing.example.test", Version: tc.version}}}}
		if err := org.LoadAllNextclouds(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("load error = %v, want %q", err, tc.want)
		}
	}
}

func TestNextcloudIdentityAndMailFrom(t *testing.T) {
	cloud := Nextcloud{SubDir: " /files/ ", AppHeader: AppHeader{Organization: &Organization{AppUsers: []app.User{{Login: "admin", Email: "admin@example.test"}}}, Admin: "admin"}}
	if cloud.SlashSubDir() != "/files" {
		t.Error("unexpected normalized subdirectory")
	}
	if !regexp.MustCompile(`^oc[a-z0-9]{10}$`).MatchString(CreateInstanceID()) {
		t.Error("invalid instance ID")
	}
	for part, want := range map[string]string{"local": "admin", "domain": "example.test"} {
		if got, err := cloud.MailFrom(part); err != nil || got != want {
			t.Errorf("MailFrom(%q) = %q, %v", part, got, err)
		}
	}
	if _, err := cloud.MailFrom("unknown"); err == nil {
		t.Error("accepted unknown address part")
	}
}

func TestNextcloudJSONOmitsEmptySubDir(t *testing.T) {
	for _, subDir := range []string{"", "files"} {
		data, err := json.Marshal(Nextcloud{SubDir: subDir})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if field, present := fields["sub_dir"]; present != (subDir != "") || (present && string(field) != `"files"`) {
			t.Errorf("SubDir %q serialized as %q, present = %t", subDir, field, present)
		}
	}
}
