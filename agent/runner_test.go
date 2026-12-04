package agent

import (
	"strings"
	"testing"
)

func TestRunAsMissingUserName(t *testing.T) {
	lines, err := RunAs("", "/tmp", "/bin/echo", "hello")
	if err == nil {
		t.Fatalf("expected error")
	}
	if lines != nil {
		t.Fatalf("expected nil lines, got %#v", lines)
	}
	if !strings.Contains(err.Error(), "missing user name") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunAsMissingDir(t *testing.T) {
	lines, err := RunAs("root", "", "/bin/echo", "hello")
	if err == nil {
		t.Fatalf("expected error")
	}
	if lines != nil {
		t.Fatalf("expected nil lines, got %#v", lines)
	}
	if !strings.Contains(err.Error(), "missing dir") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunAsMissingCommand(t *testing.T) {
	lines, err := RunAs("root", "/tmp", "")
	if err == nil {
		t.Fatalf("expected error")
	}
	if lines != nil {
		t.Fatalf("expected nil lines, got %#v", lines)
	}
	if !strings.Contains(err.Error(), "missing command") {
		t.Fatalf("unexpected error: %v", err)
	}
}
