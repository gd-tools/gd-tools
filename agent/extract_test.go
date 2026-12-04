package agent

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

func TestExtractUsesLayoutRunner(t *testing.T) {
	failure := errors.New("synthetic extractor failure")
	for _, tc := range []struct {
		name    string
		file    string
		noDir   bool
		command string
		err     error
	}{
		{name: "tar in parent", file: "bundle.tar.gz", command: "tar"},
		{name: "zip in target", file: "bundle.zip", noDir: true, command: "unzip"},
		{name: "failure", file: "bundle.zip", command: "unzip", err: failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			runner := &aptRunner{err: tc.err}
			lyt.Runner = runner
			target := lyt.DataPath("app")
			archive := lyt.DownloadsPath(tc.file)
			destination := filepath.Dir(target)
			if tc.noDir {
				destination = target
			}
			var want []string
			if tc.command == "tar" {
				want = []string{"--no-same-owner", "-xf", archive, "-C", destination}
			} else {
				want = []string{"-q", archive, "-d", destination}
			}
			status, err := Extract(lyt, archive, target, tc.noDir)
			if !errors.Is(err, tc.err) || (tc.err == nil && status == "") {
				t.Fatalf("unexpected extraction result: %q, %v", status, err)
			}
			if len(runner.calls) != 1 || runner.calls[0].Name != tc.command || !slices.Equal(runner.calls[0].Args, want) {
				t.Fatalf("extraction commands = %+v, want %s %v", runner.calls, tc.command, want)
			}
			if info, err := lyt.Stat(destination); err != nil || !info.IsDir() {
				t.Fatalf("layout destination was not created: %v", err)
			}
		})
	}
}
