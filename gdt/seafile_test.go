package main

import (
	"bytes"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/afero"
)

const seafileWorkspace = `{
 "origin":"example.test",
 "admin_local":"admin",
 "servers":[
  {"host_name":"mail","domain_name":"example.test","ssh_port":22,"tls_port":8443,"baseline":"noble-001"},
  {"host_name":"apps","domain_name":"example.test","ssh_port":22,"tls_port":8443,"baseline":"noble-001"}
 ],
 "nextclouds":[{"host_name":"cloud","domain_name":"example.test","server_fqdn":"apps.example.test","port":8040}]
}`

const seafileFQDN = "files.example.test"

func seafileWorkspaceTest(t *testing.T) (*layout.Layout, *bytes.Buffer) {
	t.Helper()
	lyt := layout.Test(t.TempDir())
	if err := lyt.WriteFile(resource.OrganizationFile, []byte(seafileWorkspace), 0o600); err != nil {
		t.Fatal(err)
	}
	previousOrg, previousUI := resource.GetCurrentOrganization(), ui.Default
	t.Cleanup(func() {
		resource.SetCurrentOrganization(previousOrg)
		ui.Default = previousUI
	})
	var output bytes.Buffer
	ui.Default = ui.New(&output, &output)
	return lyt, &output
}

func TestSeafileAdministrativeLifecycle(t *testing.T) {
	lyt, output := seafileWorkspaceTest(t)
	run := func(args ...string) string {
		t.Helper()
		output.Reset()
		if err := execute(lyt, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return output.String()
	}
	show := func(args ...string) string {
		t.Helper()
		run(append([]string{"show"}, args...)...)
		output.Reset()
		cmd := showCommand(lyt)
		cmd.SetArgs(append([]string{}, args...))
		previous := ui.Default
		ui.Default = ui.New(output, output)
		defer func() { ui.Default = previous }()
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return output.String()
	}
	reject := func(want string, args ...string) {
		t.Helper()
		before, err := lyt.ReadFile(resource.OrganizationFile)
		if err != nil {
			t.Fatal(err)
		}
		if err := execute(lyt, args); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%v: got %v, want %q", args, err, want)
		}
		after, err := lyt.ReadFile(resource.OrganizationFile)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("rejected command changed configuration: %v", err)
		}
	}
	reject("unsupported Seafile Professional version", "create", "seafile", "files", "example.test", "--version", "14.0.0")
	reject("claimed by", "create", "seafile", "cloud", "example.test")
	run("create", "seafile", "files", "example.test", "--server", "apps.example.test")
	run("create", "seafile", "second", "example.test", "--server", "apps.example.test", "--version", "13.0")
	run("update", "seafile", seafileFQDN, "--language", "en", "--region", "GB")
	stored := resource.GetCurrentOrganization()
	sea := stored.Seafiles[0]
	if sea.FQDN() != seafileFQDN || sea.Admin != "admin@example.test" || sea.AdminPassword == "" ||
		sea.Version != "13.0" || sea.Language != "en" || sea.Region != "GB" || sea.Server == nil ||
		sea.Server.FQDN() != "apps.example.test" || sea.Port == stored.Nextclouds[0].Port || sea.Port == stored.Seafiles[1].Port ||
		sea.Port == sea.Server.AppsPort {
		t.Fatalf("unexpected Seafile instance identity, version, host, port or settings")
	}
	adminPassword := sea.AdminPassword

	const login = "alice@example.test"
	run("create", "seafile:user", seafileFQDN, login)
	initialPassword := resource.GetCurrentOrganization().Seafiles[0].Users[0].InitialPassword
	if strings.Count(initialPassword, "-") != 2 {
		t.Fatal("expected a three-word initial passphrase")
	}
	run("update", "seafile:user", seafileFQDN, login, "--display-name", "Alice Example")
	if resource.GetCurrentOrganization().Seafiles[0].Users[0].InitialPassword != initialPassword {
		t.Fatal("update without --password changed the initial password")
	}

	runUserWithPassword := func(verb, login, password string) {
		t.Helper()
		output.Reset()
		cmd := NewRootCommand(lyt)
		cmd.SetOut(output)
		cmd.SetErr(output)
		cmd.SetArgs([]string{verb, "seafile:user", seafileFQDN, login, "--password", password})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%s seafile:user: %v", verb, err)
		}
		if strings.Contains(output.String(), password) {
			t.Fatalf("%s exposed the initial password", verb)
		}
	}
	const replacement = " synthetic replacement! "
	runUserWithPassword("update", login, replacement)
	if resource.GetCurrentOrganization().Seafiles[0].Users[0].InitialPassword != replacement {
		t.Fatal("update did not store the supplied initial password")
	}
	run("update", "seafile:user", seafileFQDN, login, "--password", "")
	password := resource.GetCurrentOrganization().Seafiles[0].Users[0].InitialPassword
	if strings.Count(password, "-") != 2 || password == initialPassword {
		t.Fatal("initial user passphrase was not regenerated")
	}

	const explicit = " synthetic initial! "
	runUserWithPassword("create", "bob@example.test", explicit)
	if resource.GetCurrentOrganization().Seafiles[0].Users[1].InitialPassword != explicit {
		t.Fatal("create did not store the supplied initial password")
	}
	run("delete", "seafile:user", seafileFQDN, "bob@example.test")
	reject("password must not be empty", "create", "seafile:user", seafileFQDN, "bob@example.test", "--password=")
	run("create", "seafile:group", seafileFQDN, "staff")
	reject("could not find Seafile user", "update", "seafile:group", seafileFQDN, "staff", "--add-user", "missing@example.test")
	run("update", "seafile:group", seafileFQDN, "staff", "--add-user", login)
	run("create", "seafile:library", seafileFQDN, "Drafts")
	run("update", "seafile:library", seafileFQDN, "Drafts", "Reports")
	reject("could not find Seafile library", "create", "seafile:grant", seafileFQDN, "Missing", "staff")
	reject("could not find Seafile group", "create", "seafile:grant", seafileFQDN, "Reports", "missing")
	run("create", "seafile:grant", seafileFQDN, "Reports", "staff")
	if got := show("seafile:grant", seafileFQDN, "Reports", "staff"); !strings.Contains(got, "staff -> Reports (r)") {
		t.Fatalf("unexpected default permission: %q", got)
	}
	reject("invalid Seafile permission", "update", "seafile:grant", seafileFQDN, "Reports", "staff", "--permission", "admin")
	run("update", "seafile:grant", seafileFQDN, "Reports", "staff", "--permission", "rw")

	before, err := lyt.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"seafile"}, "files.example.test (apps.example.test)"},
		{[]string{"seafile", seafileFQDN}, "Admin and library owner: admin@example.test"},
		{[]string{"seafile:user", seafileFQDN, login}, "Display name: Alice Example"},
		{[]string{"seafile:group", seafileFQDN, "staff"}, "Members: alice@example.test"},
		{[]string{"seafile:library", seafileFQDN, "Reports"}, "Reports"},
		{[]string{"seafile:grant", seafileFQDN, "Reports", "staff"}, "staff -> Reports (rw)"},
	} {
		got := show(tt.args...)
		if !strings.Contains(got, tt.want) || strings.Contains(got, password) || strings.Contains(got, adminPassword) {
			t.Fatalf("incorrect or unmasked output for %v", tt.args)
		}
	}
	after, err := lyt.ReadFile(resource.OrganizationFile)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("show changed organization.json: %v", err)
	}
	if _, err := lyt.ReadFile(resource.CurrentServerFile); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Seafile commands saved a server selection: %v", err)
	}
	for _, args := range [][]string{{}, {"organization"}} {
		if got := show(args...); !strings.Contains(got, "Seafile:\n  files.example.test (apps.example.test)") ||
			strings.Contains(got, adminPassword) || strings.Contains(got, password) {
			t.Fatalf("incorrect or unmasked organization overview for %v", args)
		}
	}

	run("delete", "nextcloud", "cloud.example.test")
	reject(seafileFQDN, "delete", "server", "apps.example.test")
	reject("remove the configured membership", "delete", "seafile:user", seafileFQDN, login)
	reject("remove the configured grants", "delete", "seafile:group", seafileFQDN, "staff")
	reject("remove the configured grants", "delete", "seafile:library", seafileFQDN, "Reports")
	reject("remove the configured grants", "update", "seafile:library", seafileFQDN, "Reports", "Other")
	reject("remove the configured resources", "delete", "seafile", seafileFQDN)
	run("delete", "seafile:grant", seafileFQDN, "Reports", "staff")
	run("update", "seafile:group", seafileFQDN, "staff", "--remove-user", login)
	run("delete", "seafile:user", seafileFQDN, login)
	run("delete", "seafile:group", seafileFQDN, "staff")
	run("delete", "seafile:library", seafileFQDN, "Reports")
	run("delete", "seafile", seafileFQDN)
	run("delete", "seafile", "second.example.test")
	if got := show("seafile"); got != "" {
		t.Fatalf("instances remain after deletion: %q", got)
	}
}

func TestSeafileLoadsLegacyVersion(t *testing.T) {
	lyt, _ := seafileWorkspaceTest(t)
	const entry = `{"host_name":"files","domain_name":"example.test","server_fqdn":"apps.example.test","version":"13.0.32","admin":"admin@example.test","port":8090}`
	config := strings.TrimSuffix(seafileWorkspace, "}") + `,"seafiles":[` + entry + `]}`
	if err := lyt.WriteFile(resource.OrganizationFile, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	org, err := resource.TryLoadOrganizationReadOnly(lyt)
	if err != nil {
		t.Fatal(err)
	}
	if got := org.Seafiles[0].Version; got != "13.0" {
		t.Fatalf("loaded version %q, want 13.0", got)
	}
	after, err := lyt.ReadFile(resource.OrganizationFile)
	if err != nil || string(after) != config {
		t.Fatalf("read-only load changed organization.json: %v", err)
	}
}

func TestSeafileLoaderRejectsConflictsAndDanglingReferences(t *testing.T) {
	lyt, _ := seafileWorkspaceTest(t)
	const entry = `{"host_name":"files","domain_name":"example.test","server_fqdn":"apps.example.test","version":"13.0","admin":"admin@example.test","port":8090}`
	for _, tt := range []struct {
		old, new, want string
	}{
		{`"port":8090`, `"port":8040`, "duplicate application port"},
		{`"host_name":"files"`, `"host_name":"cloud"`, "claimed by"},
		{"apps.example.test", "missing.example.test", "missing.example.test"},
		{`"port":8090`, `"port":8090,"groups":[{"name":"staff","members":["missing@example.test"]}]`, "references unknown user"},
		{`"port":8090`, `"port":8090,"grants":[{"library":"Reports","group":"staff","permission":"rw"}]`, "references unknown library"},
		{`"port":8090`, `"port":8090,"libraries":["Reports"],"grants":[{"library":"Reports","group":"staff","permission":"rw"}]`, "references unknown group"},
		{`"port":8090`, `"port":8090,"grants":[{"library":"Reports","group":"staff","permission":"share"}]`, "invalid permission"},
	} {
		config := strings.TrimSuffix(seafileWorkspace, "}") + `,"seafiles":[` + strings.Replace(entry, tt.old, tt.new, 1) + ` ]}`
		if err := lyt.WriteFile(resource.OrganizationFile, []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := resource.TryLoadOrganizationReadOnly(lyt); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("got %v, want %q", err, tt.want)
		}
	}
}

func TestSeafileCompletion(t *testing.T) {
	lyt, _ := seafileWorkspaceTest(t)
	for _, args := range [][]string{
		{"create", "seafile", "files", "example.test", "--server", "apps.example.test"},
		{"create", "seafile:user", seafileFQDN, "alice@example.test"},
		{"create", "seafile:group", seafileFQDN, "staff"},
		{"create", "seafile:library", seafileFQDN, "Reports"},
		{"create", "seafile:grant", seafileFQDN, "Reports", "staff"},
	} {
		if err := execute(lyt, args); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"show", "seafile", "fil"}, seafileFQDN},
		{[]string{"create", "seafile", "files", "example.test", "--version", "13"}, "13.0"},
		{[]string{"create", "seafile", "files", "example.test", "--server", "app"}, "apps.example.test"},
		{[]string{"delete", "seafile:user", seafileFQDN, "ali"}, "alice@example.test"},
		{[]string{"update", "seafile:group", seafileFQDN, "staff", "--add-user", "ali"}, "alice@example.test"},
		{[]string{"show", "seafile:library", seafileFQDN, "Rep"}, "Reports"},
		{[]string{"update", "seafile:grant", seafileFQDN, "Reports", "st"}, "staff"},
		{[]string{"update", "seafile:grant", seafileFQDN, "Reports", "staff", "--permission", ""}, "rw"},
	} {
		cmd := NewRootCommand(lyt)
		var output bytes.Buffer
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SetArgs(append([]string{"__complete"}, tt.args...))
		if err := cmd.Execute(); err != nil || !strings.Contains(output.String(), tt.want+"\n") {
			t.Fatalf("%v: got %q (%v), want %q", tt.args, output.String(), err, tt.want)
		}
	}
}

func TestResourceMembershipUpdateRollsBackOnSaveFailure(t *testing.T) {
	lyt, output := seafileWorkspaceTest(t)
	for _, args := range [][]string{
		{"create", "seafile", "files", "example.test", "--server", "apps.example.test"},
		{"create", "nextcloud:user", "cloud.example.test", "alice"},
		{"create", "nextcloud:user", "cloud.example.test", "bob"},
		{"create", "nextcloud:group", "cloud.example.test", "staff"},
		{"update", "nextcloud:group", "cloud.example.test", "staff", "--add-user", "alice"},
		{"update", "nextcloud:group", "cloud.example.test", "staff", "--add-user", "bob"},
		{"create", "seafile:user", seafileFQDN, "alice@example.test"},
		{"create", "seafile:user", seafileFQDN, "bob@example.test"},
		{"create", "seafile:group", seafileFQDN, "staff"},
		{"update", "seafile:group", seafileFQDN, "staff", "--add-user", "alice@example.test"},
		{"update", "seafile:group", seafileFQDN, "staff", "--add-user", "bob@example.test"},
	} {
		if err := execute(lyt, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	before, err := lyt.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	lyt.FS = afero.NewReadOnlyFs(lyt.FS)
	org := resource.GetCurrentOrganization()
	for _, tc := range []struct {
		command, fqdn, login string
		members              []string
	}{
		{"nextcloud:group", "cloud.example.test", "alice", org.Nextclouds[0].Groups[0].Members},
		{"seafile:group", seafileFQDN, "alice@example.test", org.Seafiles[0].Groups[0].Members},
	} {
		output.Reset()
		ui.Default = ui.New(output, output)
		expected := slices.Clone(tc.members)
		cmd := updateCommand(lyt)
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		cmd.SetArgs([]string{tc.command, tc.fqdn, "staff", "--remove-user", tc.login})
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "failed to create temporary file for "+resource.OrganizationFile) {
			t.Fatalf("%s: expected a save failure, got %v", tc.command, err)
		}
		if !slices.Equal(tc.members, expected) {
			t.Errorf("%s: failed update mutated the previous member slice", tc.command)
		}
		if strings.Contains(output.String(), "configuration for") {
			t.Errorf("%s: failed update reported success", tc.command)
		}
	}
	if !slices.Equal(org.Nextclouds[0].Groups[0].Members, []string{"alice", "bob"}) ||
		!slices.Equal(org.Seafiles[0].Groups[0].Members, []string{"alice@example.test", "bob@example.test"}) {
		t.Error("failed updates changed the organization in memory")
	}
	after, err := lyt.ReadFile(resource.OrganizationFile)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed updates changed organization.json: %v", err)
	}
}
