package main

import (
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestDomainGroupAndServerCommandsAreRegistered(t *testing.T) {
	root := NewRootCommand(layout.Test(t.TempDir()))
	for _, path := range [][]string{{"show", "domain"}, {"delete", "domain"}, {"delete", "group"}, {"delete", "server"}} {
		cmd, args, err := root.Find(path)
		if err != nil || cmd.CommandPath() != "gdt "+path[0]+" "+path[1] || len(args) != 0 || cmd.RunE == nil {
			t.Errorf("missing command %v: %v", path, err)
		}
	}
}
