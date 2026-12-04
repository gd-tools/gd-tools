package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestWordPressCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, action := range []string{"create", "show", "update", "delete", "deploy"} {
		cmd, args, err := root.Find([]string{action, "wordpress"})
		if err != nil || cmd.CommandPath() != "gdt "+action+" wordpress" || len(args) != 0 || cmd.RunE == nil {
			t.Errorf("gdt %s wordpress is missing: args = %v, error = %v", action, args, err)
		}
	}
}
