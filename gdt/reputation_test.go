package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
)

func TestReputationCommandsAreAbsent(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, action := range []string{"create", "show", "update", "delete"} {
		cmd, args, err := root.Find([]string{action, "reputation"})
		if err == nil && cmd.CommandPath() == "gdt "+action+" reputation" {
			t.Errorf("obsolete %s reputation command still registered, args = %v", action, args)
		}
	}
}

func TestSelfcareAdminCompletion(t *testing.T) {
	for _, action := range []string{"create", "update"} {
		root := NewRootCommand(layout.Test(t.TempDir()))
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs([]string{"__complete", action, "account", "--is-a"})
		if err := root.Execute(); err != nil || !strings.Contains(out.String(), "--is-admin") {
			t.Fatalf("%s account completion: %q, %v", action, out.String(), err)
		}
	}
}

func TestRestrictedDomainCLI(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	previous := resource.GetCurrentOrganization()
	t.Cleanup(func() { resource.SetCurrentOrganization(previous) })
	const original = `{"origin":"example.test","restricted_domains":[]}`
	if _, err := resource.SaveFile(lyt.FS, resource.OrganizationFile, []byte(original)); err != nil {
		t.Fatal(err)
	}
	if err := execute(lyt, []string{"show", "restricted-domain"}); err != nil {
		t.Fatal(err)
	}
	if data, err := lyt.ReadFile(resource.OrganizationFile); err != nil || string(data) != original {
		t.Fatal("show modified workspace")
	}
	if err := execute(lyt, []string{"create", "restricted-domain", "Example.org."}); err != nil {
		t.Fatal(err)
	}
	cmd := NewRootCommand(lyt)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"__complete", "delete", "restricted-domain", "exa"})
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "example.org\n") {
		t.Fatalf("completion: %q, %v", out.String(), err)
	}
	if err := execute(lyt, []string{"delete", "restricted-domain", "EXAMPLE.ORG"}); err != nil {
		t.Fatal(err)
	}
	if data, err := lyt.ReadFile(resource.OrganizationFile); err != nil || !bytes.Contains(data, []byte(`"restricted_domains": []`)) {
		t.Fatal("empty list not persisted")
	}
}
