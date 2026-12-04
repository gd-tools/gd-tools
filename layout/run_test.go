package layout

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestOSReturnerOutputDir(t *testing.T) {
	dir := t.TempDir()
	lines, err := (OSReturner{}).OutputDir(dir, "pwd")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(lines, []string{dir}) {
		t.Fatalf("got %q, want %q", lines, dir)
	}
}

func TestOSRunnerRunDir(t *testing.T) {
	dir := t.TempDir()
	err := (OSRunner{}).RunDir(dir, "touch", "created")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "created")); err != nil {
		t.Fatal(err)
	}
}

func TestOSReturnerOutputEnv(t *testing.T) {
	lines, err := (OSReturner{}).OutputEnv([]string{"GD_TEST_VAR=hello"}, "sh", "-c", "printf '%s\\n%s\\n' \"$GD_TEST_VAR\" \"$LC_ALL\"")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"hello", "C"}
	if !slices.Equal(lines, want) {
		t.Fatalf("got %q, want %q", lines, want)
	}
}

func TestOSReturnerOutputLines(t *testing.T) {
	lines, err := (OSReturner{}).Output("printf", "first\nsecond\n")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(lines, []string{"first", "second"}) {
		t.Fatalf("unexpected lines: %q", lines)
	}
}

func TestOSReturnerEmptyOutput(t *testing.T) {
	lines, err := (OSReturner{}).Output("printf", "")
	if err != nil {
		t.Fatal(err)
	}
	if lines != nil {
		t.Fatalf("expected nil, got %q", lines)
	}
}

func TestOSReturnerError(t *testing.T) {
	_, err := (OSReturner{}).Output("sh", "-c", "exit 7")
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestNoopDir(t *testing.T) {
	if err := (NoopRunner{}).RunDir("/missing", "nonexistent"); err != nil {
		t.Fatal(err)
	}
	lines, err := (NoopReturner{}).OutputDir("/missing", "nonexistent")
	if err != nil || lines != nil {
		t.Fatalf("got %q, %v", lines, err)
	}
}

func TestRawOutputDir(t *testing.T) {
	lyt := Layout{Returner: OSReturner{}}
	out, err := lyt.OutputCommandRawDir(t.TempDir(), "printf", "{\"enabled\":{}}\n")
	if err != nil {
		t.Fatal(err)
	}
	if out != "{\"enabled\":{}}\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestLayoutRunCommandEnvDir(t *testing.T) {
	lyt := Layout{Runner: OSRunner{}}
	dir := t.TempDir()
	env := []string{"GD_LAYOUT_TEST=custom value", "LC_ALL=override"}
	if err := lyt.RunCommandEnvDir(env, dir, "sh", "-c", `printf '%s\n' "$GD_LAYOUT_TEST" "$LC_ALL" > result`); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(dir, "result"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "custom value\nC\n"; string(out) != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestOSReturnerKeepsCombinedOutputOnFailure(t *testing.T) {
	out, err := (OSReturner{}).Output("sh", "-c", `printf 'stdout\n\n'; printf 'stderr\n' >&2; exit 7`)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("error = %v, want exit status 7", err)
	}
	if want := []string{"stdout", "", "stderr"}; !slices.Equal(out, want) {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestLayoutRawOutputPreservesLines(t *testing.T) {
	lyt := Layout{Returner: OSReturner{}}
	out, err := lyt.OutputCommandRaw("printf", " first\n\nsecond \n\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := " first\n\nsecond \n\n"; out != want {
		t.Errorf("raw output = %q, want %q", out, want)
	}
}

func TestLayoutRawOutputKeepsCombinedOutputOnFailure(t *testing.T) {
	lyt := Layout{Returner: OSReturner{}}
	dir := t.TempDir()
	out, err := lyt.OutputCommandRawDir(dir, "sh", "-c", `printf '%s\n' "$PWD"; printf 'failure\n\n' >&2; exit 7`)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("error = %v, want exit status 7", err)
	}
	if want := dir + "\nfailure\n\n"; out != want {
		t.Errorf("raw output = %q, want %q", out, want)
	}
}

func TestLayoutRawOutputUsesNoopReturner(t *testing.T) {
	lyt := Test(t.TempDir())
	if out, err := lyt.OutputCommandRawDir("/missing", "nonexistent"); out != "" || err != nil {
		t.Errorf("no-op output = %q, %v", out, err)
	}
}

func TestLayoutRawOutputHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	lyt := Layout{Returner: OSReturner{}}
	output, err := lyt.OutputCommandRawDirContext(ctx, t.TempDir(), nil, "sh", "-c", "echo started")
	if output != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("output = %q, error = %v", output, err)
	}
}
