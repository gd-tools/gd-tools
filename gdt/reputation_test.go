package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestReputationCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, action := range []string{"create", "show", "update", "delete"} {
		cmd, args, err := root.Find([]string{action, "reputation"})
		if err != nil || cmd.CommandPath() != "gdt "+action+" reputation" || len(args) != 0 || cmd.RunE == nil {
			t.Errorf("gdt %s reputation is missing: args = %v, error = %v", action, args, err)
		}
	}
}
