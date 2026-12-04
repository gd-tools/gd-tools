//go:build embedagent

package deploy

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/foundation"
)

func TestEmbeddedAgentTargetAndVersion(t *testing.T) {
	data, err := bootstrapAgentBinary()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if binary.Class != elf.ELFCLASS64 || binary.Machine != elf.EM_X86_64 {
		t.Fatal("embedded agent is not an amd64 ELF executable")
	}
	for _, segment := range binary.Progs {
		if segment.Type == elf.PT_INTERP {
			t.Fatal("embedded agent is dynamically linked")
		}
	}
	info, err := buildinfo.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	settings := make(map[string]string)
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if settings["GOOS"] != "linux" || info.Path != "github.com/gd-tools/gd-tools/gd-tools" {
		t.Fatal("embedded payload is not the Linux gd-tools agent")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return
	}
	path := filepath.Join(t.TempDir(), "gd-tools")
	if err := os.WriteFile(path, data, 0o700); err != nil {
		t.Fatal(err)
	}
	output, err := exec.CommandContext(t.Context(), path, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("run embedded agent version command: %v: %s", err, output)
	}
	want := "gd-tools version " + foundation.Version + " (" + foundation.Date + ")"
	if got := strings.TrimSpace(string(output)); got != want {
		t.Fatalf("embedded agent version = %q, want %q", got, want)
	}
}
