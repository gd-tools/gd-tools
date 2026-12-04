package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestOwnCloudCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, verb := range []string{"create", "show", "update", "delete", "deploy"} {
		cmd, args, err := root.Find([]string{verb, "owncloud"})
		if err != nil {
			t.Fatal(err)
		}
		if cmd.CommandPath() != "gdt "+verb+" owncloud" || len(args) != 0 || cmd.RunE == nil {
			t.Fatalf("unexpected command %q with remaining args %v", cmd.CommandPath(), args)
		}
	}
}
