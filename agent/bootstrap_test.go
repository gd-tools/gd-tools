package agent

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func writeTestBootstrapArchive(t *testing.T, lyt *layout.Layout, files map[string]string) {
	t.Helper()
	var buffer bytes.Buffer
	archive := tar.NewWriter(&buffer)
	for name, content := range files {
		if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	path := lyt.BootstrapArchive()
	if err := lyt.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := lyt.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadServiceFileRejectsMissingOrEmptyUnit(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"another.service", "missing gd-tools.service"},
		{"gd-tools.service", "empty gd-tools.service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			writeTestBootstrapArchive(t, lyt, map[string]string{tc.name: ""})
			if _, err := loadServiceFile(lyt); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("loadServiceFile = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestBootstrapWritesUnitAndReloadsOnlyOnChange(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	const unit = "[Service]\nExecStart=/test/agent\n"
	writeTestBootstrapArchive(t, lyt, map[string]string{"gd-tools.service": unit})
	runner := &aptRunner{}
	lyt.Runner = runner
	for range 2 {
		if err := RunBootstrap(lyt); err != nil {
			t.Fatal(err)
		}
	}
	var calls []string
	for _, call := range runner.calls {
		calls = append(calls, strings.Join(append([]string{call.Name}, call.Args...), " "))
	}
	want := []string{"systemctl daemon-reload", "systemctl enable gd-tools", "systemctl restart gd-tools", "systemctl enable gd-tools", "systemctl restart gd-tools"}
	if !slices.Equal(calls, want) {
		t.Fatalf("bootstrap calls = %v, want %v", calls, want)
	}
	unitPath := lyt.ServicePath("gd-tools.service")
	if data, err := lyt.ReadFile(unitPath); err != nil || string(data) != unit {
		t.Fatalf("installed unit = %q: %v", data, err)
	}
	if info, err := lyt.Stat(unitPath); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("%s: expected mode 0644: %v", unitPath, err)
	}
	if _, err := lyt.Stat(lyt.EtcPath("bash_completion.d", "gd-tools")); !os.IsNotExist(err) {
		t.Fatalf("bootstrap installed Bash completion: %v", err)
	}
}
