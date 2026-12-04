package layout

import (
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
)

func TestProdLayout(t *testing.T) {
	lyt := Prod()

	if lyt == nil {
		t.Fatal("expected layout")
	}

	if lyt.FS == nil {
		t.Fatal("missing filesystem")
	}

	if lyt.Runner == nil {
		t.Fatal("missing runner")
	}

	if lyt.Returner == nil {
		t.Fatal("missing returner")
	}

	if lyt.Root != "/root" {
		t.Fatalf("unexpected root path: %q", lyt.Root)
	}

	if lyt.Var != "/var" {
		t.Fatalf("unexpected var path: %q", lyt.Var)
	}

	if lyt.Etc != "/etc" {
		t.Fatalf("unexpected etc path: %q", lyt.Etc)
	}

	if lyt.Bin != "/usr/local/bin" {
		t.Fatalf("unexpected bin path: %q", lyt.Bin)
	}

	if lyt.Run != "/run" {
		t.Fatalf("unexpected run path: %q", lyt.Run)
	}

	if lyt.Proc != "/proc" {
		t.Fatalf("unexpected proc path: %q", lyt.Proc)
	}
}

func TestTestLayout(t *testing.T) {
	base := "/tmp/test-layout"
	lyt := Test(base)

	if lyt == nil {
		t.Fatal("expected layout")
	}

	if lyt.FS == nil {
		t.Fatal("missing filesystem")
	}

	if _, ok := lyt.FS.(*afero.MemMapFs); !ok {
		t.Fatalf("expected afero.MemMapFs, got %T", lyt.FS)
	}

	if lyt.Root != filepath.Join(base, "root") {
		t.Fatalf("unexpected root path: %q", lyt.Root)
	}

	if lyt.Var != filepath.Join(base, "var") {
		t.Fatalf("unexpected var path: %q", lyt.Var)
	}

	if lyt.Etc != filepath.Join(base, "etc") {
		t.Fatalf("unexpected etc path: %q", lyt.Etc)
	}

	if lyt.Bin != filepath.Join(base, "bin") {
		t.Fatalf("unexpected bin path: %q", lyt.Bin)
	}

	if lyt.Run != filepath.Join(base, "run") {
		t.Fatalf("unexpected run path: %q", lyt.Run)
	}

	if lyt.Proc != filepath.Join(base, "proc") {
		t.Fatalf("unexpected proc path: %q", lyt.Proc)
	}
}
