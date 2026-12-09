package deploy

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

func TestDeployConfigureResolvesExplicitAppHost(t *testing.T) {
	org := &resource.Organization{Servers: []resource.Server{
		{HostName: "apps", DomainName: "example.test"},
		{HostName: "other", DomainName: "example.test"},
	}}
	host := &org.Servers[0]
	header := resource.AppHeader{Server: host, ServerFQDN: host.FQDN(), HostName: "site", DomainName: "example.test"}
	org.Nextclouds = []resource.Nextcloud{{AppHeader: header}}
	org.OwnClouds = []resource.OwnCloud{{AppHeader: header}}
	org.WordPresses = []resource.WordPress{{AppHeader: header}}
	org.Seafiles = []resource.Seafile{{AppHeader: header}}

	previous := resource.GetCurrentOrganization()
	t.Cleanup(func() { resource.SetCurrentOrganization(previous) })
	resource.SetCurrentOrganization(org)

	for _, tc := range []struct {
		name   string
		hasApp func(*DeployContext) bool
	}{
		{"nextcloud", func(d *DeployContext) bool { return d.Nextcloud == &org.Nextclouds[0] }},
		{"owncloud", func(d *DeployContext) bool { return d.OwnCloud == &org.OwnClouds[0] }},
		{"wordpress", func(d *DeployContext) bool { return d.WordPress == &org.WordPresses[0] }},
		{"seafile", func(d *DeployContext) bool { return d.Seafile == &org.Seafiles[0] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: tc.name + " <fqdn>"}
			for _, selected := range []string{"", org.Servers[1].FQDN()} {
				org.CurrentServer = selected
				dctx := &DeployContext{}
				err := deployConfigure(cmd, []string{"site.example.test"}, dctx)
				if err != nil || dctx.Server != host || !tc.hasApp(dctx) {
					t.Fatalf("explicit app did not resolve to its hosting server: %v", err)
				}
				if org.CurrentServer != selected {
					t.Fatal("configuration changed the selection before deployment succeeded")
				}
			}

			dctx := &DeployContext{}
			err := deployConfigure(cmd, []string{"missing.example.test"}, dctx)
			if err == nil || !strings.Contains(err.Error(), "missing.example.test") || dctx.Server != nil {
				t.Fatalf("unknown app resolved a deployment target: %v", err)
			}
		})
	}
}

func TestFinishAppDeploymentSelectsHostOnSuccess(t *testing.T) {
	previous := ui.Default
	t.Cleanup(func() { ui.Default = previous })

	failed := errors.New("synthetic deployment failure")
	for _, tc := range []struct {
		name      string
		dry       bool
		deployErr error
		want      string
	}{
		{"success", false, nil, "apps.example.test"},
		{"failure", false, failed, "old.example.test"},
		{"dry run", true, nil, "old.example.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			ui.AddUserInterfaceFlags(cmd)
			var args []string
			if tc.dry {
				args = []string{"--" + ui.FlagDry}
			}
			if err := cmd.ParseFlags(args); err != nil {
				t.Fatal(err)
			}
			if err := ui.Configure(cmd); err != nil {
				t.Fatal(err)
			}

			lyt := layout.Test(t.TempDir())
			org := &resource.Organization{Layout: lyt}
			if err := org.SaveCurrentServer("old.example.test"); err != nil {
				t.Fatal(err)
			}
			dctx := &DeployContext{Organization: org, Server: &resource.Server{HostName: "apps", DomainName: "example.test"}}
			if err := dctx.finishAppDeployment(tc.deployErr); err != tc.deployErr {
				t.Fatalf("finishAppDeployment: got %v, want %v", err, tc.deployErr)
			}
			data, err := lyt.ReadFile(resource.CurrentServerFile)
			if err != nil || string(data) != tc.want+"\n" || org.CurrentServer != tc.want {
				t.Fatalf("server selection = %q in memory, %q on disk, error %v", org.CurrentServer, data, err)
			}
		})
	}
}

func TestDeploySeafileCompletions(t *testing.T) {
	previous := resource.GetCurrentOrganization()
	t.Cleanup(func() { resource.SetCurrentOrganization(previous) })
	resource.SetCurrentOrganization(&resource.Organization{Seafiles: []resource.Seafile{
		{AppHeader: resource.AppHeader{HostName: "files", DomainName: "example.test"}},
		{AppHeader: resource.AppHeader{HostName: "other", DomainName: "example.test"}},
	}})

	cmd, _, err := DeployCommand(layout.Test(t.TempDir())).Find([]string{"seafile"})
	if err != nil || cmd.Name() != "seafile" {
		t.Fatalf("Seafile command missing: %v", err)
	}
	names, directive := cmd.ValidArgsFunction(cmd, nil, "fil")
	if len(names) != 1 || names[0] != "files.example.test" || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Fatalf("unexpected completions: %v (%v)", names, directive)
	}
	names, _ = cmd.ValidArgsFunction(cmd, names, "")
	if len(names) != 0 {
		t.Fatalf("unexpected completions after the FQDN: %v", names)
	}
}
