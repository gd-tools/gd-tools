package main

import (
	"bytes"
	"strings"
	"testing"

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
