package main

import (
	"strings"
	"testing"
)

func TestWorkspaceLockRejectsConcurrentCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	first, err := lockWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Close() })
	if second, err := lockWorkspace(); err == nil {
		_ = second.Close()
		t.Fatal("another command acquired the workspace lock")
	} else if !strings.Contains(err.Error(), "another gdt command") {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := lockWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
}
