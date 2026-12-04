package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestUpdateNextcloudIsRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	cmd, args, err := root.Find([]string{"update", "nextcloud"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.CommandPath() != "gdt update nextcloud" || len(args) != 0 || cmd.RunE == nil {
		t.Fatalf("unexpected command %q with remaining args %v", cmd.CommandPath(), args)
	}
}
