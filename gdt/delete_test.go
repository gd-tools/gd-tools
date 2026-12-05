package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestNextcloudResourceCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, verb := range []string{"create", "show", "update", "delete"} {
		for _, kind := range []string{"nextcloud:user", "nextcloud:group", "nextcloud:app", "nextcloud:folder", "nextcloud:grant"} {
			cmd, args, err := root.Find([]string{verb, kind})
			if err != nil || cmd.CommandPath() != "gdt "+verb+" "+kind || len(args) != 0 || cmd.RunE == nil {
				t.Fatalf("missing command %s %s: %v", verb, kind, err)
			}
		}
	}
}
