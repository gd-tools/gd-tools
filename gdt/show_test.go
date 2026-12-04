package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

func TestShowCommandsDisplayIdenticalAppLocations(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	var output bytes.Buffer
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	ui.Default = ui.New(&output, &output)
	resource.SetCurrentOrganization(&resource.Organization{
		CurrentServer: "apps.example.test",
		Nextclouds: []resource.Nextcloud{
			{AppHeader: resource.AppHeader{HostName: "cloud", DomainName: "example.test", ServerFQDN: "storage.example.test"}, SubDir: "/service/"},
			{AppHeader: resource.AppHeader{HostName: "cloud-root", DomainName: "example.test", ServerFQDN: "apps.example.test"}},
		},
		OwnClouds: []resource.OwnCloud{
			{AppHeader: resource.AppHeader{HostName: "files", DomainName: "example.test", ServerFQDN: "apps.example.test"}},
		},
		WordPresses: []resource.WordPress{
			{AppHeader: resource.AppHeader{HostName: "www", DomainName: "example.test", ServerFQDN: "web.example.test"}},
		},
	})

	run := func(args ...string) string {
		t.Helper()
		output.Reset()
		cmd := showCommand(lyt)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return output.String()
	}
	got := run()
	if explicit := run("organization"); explicit != got {
		t.Fatalf("show and show organization differ:\n%s\n%s", got, explicit)
	}
	for _, want := range []string{
		"Nextclouds:\n  cloud.example.test/service (storage.example.test)\n  cloud-root.example.test (apps.example.test)\n",
		"OwnClouds:\n  files.example.test (apps.example.test)\n",
		"WordPress:\n  www.example.test (web.example.test)\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("overview omits %q", want)
		}
	}
}

func TestHelpAndCompletionPreserveLDAPPasswordData(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	// Structurally valid PHC data that does not match the stored password.
	const staleHash = "$argon2id$v=19$m=8,t=1,p=1$c3ludGhldGlj$AAAAAAAAAAAAAAAAAAAAAA"
	org := &resource.Organization{Layout: lyt, Origin: "example.test", MailHost: resource.DefaultMailHost, WebmailHost: resource.DefaultWebmailHost, AdminName: "Synthetic Admin", AdminLocal: "admin", RelayName: "Synthetic Relay", RelayLocal: "relay", AdminPswd: "synthetic", RelayPswd: "synthetic", AppPassword: "synthetic",
		AppUsers: []app.User{
			{Login: "alice", LastName: "Alice", Password: "manually-edited", PswdHash: staleHash},
			{Login: "bob", LastName: "Bob", Password: "synthetic"},
		},
	}
	if err := org.SaveOrganization(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--help"}, {"__complete", "show", "user", ""}} {
		if err := execute(lyt, args); err != nil {
			t.Fatal(err)
		}
		if users := resource.GetCurrentOrganization().AppUsers; !slices.Equal(users, org.AppUsers) {
			t.Fatalf("%v changed the loaded user data", args)
		}
		var stored resource.Organization
		if err := resource.LoadJSON(lyt.FS, resource.OrganizationFile, &stored); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(stored.AppUsers, org.AppUsers) {
			t.Fatalf("%v changed the persisted user data", args)
		}
	}
	if entries, err := os.ReadDir(cache); err != nil || len(entries) != 0 {
		t.Fatalf("help or completion wrote to the locale cache: %v, %v", entries, err)
	}

}

func TestDomainOverviewLeavesMissingSelectionAbsent(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	data := []byte(`{"origin":"example.test","servers":[{"host_name":"mail","domain_name":"example.test","ssh_port":22,"tls_port":4711,"baseline":"noble-001"}],"domains":[{"dom_name":"example.test","webmail":{"port":8030}}]}`)
	if err := lyt.WriteFile(resource.OrganizationFile, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := execute(lyt, []string{"show", "domain", "--quiet"}); err != nil {
		t.Fatal(err)
	}
	if _, err := lyt.ReadFile(resource.CurrentServerFile); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("overview persisted a fallback selection: %v", err)
	}
}
