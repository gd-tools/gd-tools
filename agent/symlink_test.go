package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSymlinkCreatesNewLink(t *testing.T) {
	dir := t.TempDir()

	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")

	if err := os.WriteFile(target, []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}

	msg, changed, err := Symlink(target, link)
	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatalf("expected changed=true")
	}

	if !strings.Contains(msg, "has been created") {
		t.Fatalf("unexpected message: %q", msg)
	}

	current, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}

	if current != target {
		t.Fatalf("expected link target %q, got %q", target, current)
	}
}

func TestSymlinkIsUpToDate(t *testing.T) {
	dir := t.TempDir()

	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")

	if err := os.WriteFile(target, []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	msg, changed, err := Symlink(target, link)
	if err != nil {
		t.Fatal(err)
	}

	if changed {
		t.Fatalf("expected changed=false")
	}

	if !strings.Contains(msg, "is up to date") {
		t.Fatalf("unexpected message: %q", msg)
	}
}

func TestSymlinkUpdatesExistingLink(t *testing.T) {
	dir := t.TempDir()

	oldTarget := filepath.Join(dir, "old-target")
	newTarget := filepath.Join(dir, "new-target")
	link := filepath.Join(dir, "link")

	if err := os.WriteFile(oldTarget, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newTarget, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(oldTarget, link); err != nil {
		t.Fatal(err)
	}

	msg, changed, err := Symlink(newTarget, link)
	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatalf("expected changed=true")
	}

	if !strings.Contains(msg, "has been updated") {
		t.Fatalf("unexpected message: %q", msg)
	}

	current, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}

	if current != newTarget {
		t.Fatalf("expected link target %q, got %q", newTarget, current)
	}
}

func TestSymlinkReplacesRegularFile(t *testing.T) {
	dir := t.TempDir()

	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")

	if err := os.WriteFile(target, []byte("target"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(link, []byte("regular file"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, changed, err := Symlink(target, link)
	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatalf("expected changed=true")
	}

	current, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}

	if current != target {
		t.Fatalf("expected link target %q, got %q", target, current)
	}
}

func TestSymlinkCreatesParentDirectory(t *testing.T) {
	dir := t.TempDir()

	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "sub", "dir", "link")

	if err := os.WriteFile(target, []byte("target"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, changed, err := Symlink(target, link)
	if err != nil {
		t.Fatal(err)
	}

	if !changed {
		t.Fatalf("expected changed=true")
	}

	current, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}

	if current != target {
		t.Fatalf("expected link target %q, got %q", target, current)
	}
}

func TestSymlinkRejectsMissingTarget(t *testing.T) {
	_, _, err := Symlink("", "/tmp/link")
	if err == nil {
		t.Fatalf("expected error")
	}

	if !strings.Contains(err.Error(), "missing target") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSymlinkRejectsMissingPath(t *testing.T) {
	_, _, err := Symlink("/tmp/target", "")
	if err == nil {
		t.Fatalf("expected error")
	}

	if !strings.Contains(err.Error(), "missing path") {
		t.Fatalf("unexpected error: %v", err)
	}
}
