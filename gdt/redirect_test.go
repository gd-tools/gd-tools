package main

import (
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestRedirectCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, action := range []string{"create", "show", "delete"} {
		path := []string{action, "redirect"}
		cmd, args, err := root.Find(path)
		if err != nil || cmd.CommandPath() != "gdt "+action+" redirect" || len(args) != 0 || cmd.RunE == nil {
			t.Errorf("could not find active command %q: args = %v, error = %v", slices.Concat([]string{"gdt"}, path), args, err)
		}
	}
}
