package domain

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/cobra"
)

func TestUpdateDomainUsesExplicitName(t *testing.T) {
	org, _ := testDomainCommands(t)
	cmd := UpdateDomainCommand(org.Layout)
	names, directive := cmd.ValidArgsFunction(cmd, nil, "other")
	if !slices.Equal(names, []string{"other.test"}) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Fatalf("completion = %v, %v", names, directive)
	}

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--display-name=Updated"}, "accepts 1 arg"},
		{[]string{"missing.test", "--display-name=Updated"}, "could not find domain"},
		{[]string{"bad name.test", "--display-name=Updated"}, "invalid label"},
	} {
		err := executeDomain(UpdateDomainCommand(org.Layout), tc.args...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("update %v = %v, want %q", tc.args, err, tc.want)
		}
	}
	if err := executeDomain(cmd, "OTHER.TEST.", "--display-name=Updated"); err != nil {
		t.Fatal(err)
	}
	var saved resource.Organization
	if err := resource.LoadJSON(org.Layout.FS, resource.OrganizationFile, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Domains) != 2 || saved.Domains[0].DisplayName != "" || saved.Domains[1].DisplayName != "Updated" {
		t.Fatal("update did not affect only the named domain")
	}
}

func TestUpdateDomainRejectsNewConflictingNames(t *testing.T) {
	org, _ := testDomainCommands(t)
	org.Servers = []resource.Server{
		{HostName: "mail", DomainName: org.Origin},
		{HostName: "apps", DomainName: org.Origin},
	}
	org.MailServer = &org.Servers[0]
	selected := org.Servers[1].FQDN()
	for _, name := range []string{"imap", "transport"} {
		org.Redirects = append(org.Redirects, resource.Redirect{AppHeader: resource.AppHeader{
			HostName: name, DomainName: "other.test", ServerFQDN: selected,
		}})
	}
	if err := org.SaveOrganizationForServer(selected); err != nil {
		t.Fatal(err)
	}
	before, err := org.Layout.ReadFile(resource.OrganizationFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ flag, fqdn string }{
		{"--alias=transport", "transport.other.test"},
		{"--legacy", "imap.other.test"},
	} {
		err := executeDomain(UpdateDomainCommand(org.Layout), "other.test", tc.flag)
		if err == nil || !strings.Contains(err.Error(), tc.fqdn) ||
			!strings.Contains(err.Error(), "Domain") || !strings.Contains(err.Error(), "Redirect") {
			t.Fatalf("unexpected collision error: %v", err)
		}
		if org.Domains[1].Alias != "" || org.Domains[1].Legacy || org.CurrentServer != selected {
			t.Fatal("rejected update changed the organization in memory")
		}
		if after, err := org.Layout.ReadFile(resource.OrganizationFile); err != nil || !bytes.Equal(before, after) {
			t.Fatalf("rejected update changed organization.json: %v", err)
		}
		if data, err := org.Layout.ReadFile(resource.CurrentServerFile); err != nil || string(data) != selected+"\n" {
			t.Fatalf("rejected update changed the current server: %v", err)
		}
	}
}
