package resource

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"
)

type renameFailureFS struct {
	afero.Fs
	cause error
}

func (f renameFailureFS) Rename(_, _ string) error { return f.cause }

func TestSaveFilePreservesExistingDataWhenRenameFails(t *testing.T) {
	mem := afero.NewMemMapFs()
	path := filepath.Join("private", "org.json")
	if changed, err := SaveFile(mem, path, []byte("original")); err != nil || !changed {
		t.Fatalf("initial save = %t, %v", changed, err)
	}
	for name, want := range map[string]fs.FileMode{"private": 0o700, path: 0o600} {
		info, err := mem.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s permissions = %o, want %o", name, info.Mode().Perm(), want)
		}
	}
	if changed, err := SaveFile(afero.NewReadOnlyFs(mem), path, []byte("original")); err != nil || changed {
		t.Errorf("identical save = %t, %v", changed, err)
	}
	cause := errors.New("rename failed")
	if changed, err := SaveFile(renameFailureFS{mem, cause}, path, []byte("changed")); changed || !errors.Is(err, cause) {
		t.Errorf("failed save = %t, %v", changed, err)
	}
	if got, err := LoadFile(mem, path); err != nil || string(got) != "original" {
		t.Errorf("original file = %q, %v", got, err)
	}
	entries, err := afero.ReadDir(mem, "private")
	if err != nil || len(entries) != 1 || entries[0].Name() != "org.json" {
		t.Errorf("unexpected files after failed save: %v, %v", entries, err)
	}
}

func TestJSONPersistenceAndErrors(t *testing.T) {
	mem := afero.NewMemMapFs()
	const path = "org.json"
	input := struct {
		Name string `json:"name"`
	}{Name: "example"}
	if changed, err := SaveJSON(mem, path, input); !changed || err != nil {
		t.Fatalf("SaveJSON = %t, %v", changed, err)
	}
	raw, err := LoadFile(mem, path)
	if err != nil || string(raw) != "{\n  \"name\": \"example\"\n}\n" {
		t.Fatalf("file = %q, %v", raw, err)
	}
	result := input
	result.Name = ""
	if err := LoadJSON(mem, path, &result); err != nil || result != input {
		t.Errorf("LoadJSON = %+v, %v", result, err)
	}
	if err := LoadJSON(mem, "missing.json", &result); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file = %v", err)
	}
	if err := afero.WriteFile(mem, path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadJSON(mem, path, &result); err == nil || !strings.Contains(err.Error(), "failed to decode org.json") {
		t.Errorf("invalid JSON = %v", err)
	}
}

type synchronizedRenameFS struct {
	afero.Fs
	ready   chan<- string
	release <-chan struct{}
}

func (f synchronizedRenameFS) Rename(from, to string) error {
	f.ready <- from
	<-f.release
	return f.Fs.Rename(from, to)
}

func TestConcurrentSavesUseSeparateTemporaryFiles(t *testing.T) {
	mem := afero.NewOsFs()
	dir := t.TempDir()
	path := filepath.Join(dir, "organization.json")
	ready := make(chan string, 2)
	release := make(chan struct{})
	results := make(chan error, 2)
	filesystem := synchronizedRenameFS{mem, ready, release}
	for _, value := range []string{"first", "second"} {
		go func() {
			_, err := SaveFile(filesystem, path, []byte(value))
			results <- err
		}()
	}

	var temporary []string
	for range 2 {
		select {
		case name := <-ready:
			temporary = append(temporary, name)
		case err := <-results:
			close(release)
			t.Fatalf("save completed before rename: %v", err)
		}
	}
	close(release)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if temporary[0] == temporary[1] || filepath.Dir(temporary[0]) != dir || filepath.Dir(temporary[1]) != dir {
		t.Errorf("expected distinct temporary paths beside the target, got %v", temporary)
	}
	data, err := LoadFile(mem, path)
	if err != nil || (string(data) != "first" && string(data) != "second") {
		t.Errorf("final file = %q, %v", data, err)
	}
}
