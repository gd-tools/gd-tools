package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestDeleteUserIsRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	cmd, args, err := root.Find([]string{"delete", "user"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.CommandPath() != "gdt delete user" || len(args) != 0 || cmd.RunE == nil {
		t.Fatalf("unexpected command %q with remaining args %v", cmd.CommandPath(), args)
	}
}
