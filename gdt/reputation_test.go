package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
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
