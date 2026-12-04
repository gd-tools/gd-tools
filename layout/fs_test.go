package layout

import (
	"io"
	"testing"
)

func TestLayoutFileOperations(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	dir := lyt.DataPath("example")
	file := lyt.DataPath("example", "test.txt")

	if err := lyt.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := lyt.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := lyt.Stat(file)
	if err != nil {
		t.Fatal(err)
	}

	if info.IsDir() {
		t.Fatal("expected file, got directory")
	}

	data, err := lyt.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "hello" {
		t.Fatalf("unexpected file content: %q", string(data))
	}
}

func TestLayoutCreateAndOpen(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	file := lyt.DataPath("created.txt")

	f, err := lyt.Create(file)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Write([]byte("created")); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	f, err = lyt.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "created" {
		t.Fatalf("unexpected content: %q", string(data))
	}
}

func TestLayoutReadDir(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	dir := lyt.DataPath("dir")

	if err := lyt.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := lyt.WriteFile(lyt.DataPath("dir", "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := lyt.WriteFile(lyt.DataPath("dir", "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := lyt.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("unexpected entry count: got %d want 2", len(entries))
	}
}

func TestLayoutRenameAndRemove(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	oldPath := lyt.DataPath("old.txt")
	newPath := lyt.DataPath("new.txt")

	if err := lyt.WriteFile(oldPath, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := lyt.Rename(oldPath, newPath); err != nil {
		t.Fatal(err)
	}

	if _, err := lyt.Stat(oldPath); err == nil {
		t.Fatal("expected old path to be gone")
	}

	if _, err := lyt.Stat(newPath); err != nil {
		t.Fatal(err)
	}

	if err := lyt.Remove(newPath); err != nil {
		t.Fatal(err)
	}

	if _, err := lyt.Stat(newPath); err == nil {
		t.Fatal("expected new path to be removed")
	}
}

func TestLayoutRemoveAll(t *testing.T) {
	lyt := Test("/tmp/gd-tools")

	dir := lyt.DataPath("tree")
	file := lyt.DataPath("tree", "file.txt")

	if err := lyt.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := lyt.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := lyt.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}

	if _, err := lyt.Stat(dir); err == nil {
		t.Fatal("expected tree to be removed")
	}
}
