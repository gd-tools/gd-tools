package agent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

// Extract extracts an archive into the target parent directory.
func Extract(lyt *layout.Layout, file, target string, noDir bool) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if file == "" {
		return "", fmt.Errorf("missing file in Extract()")
	}
	if target == "" {
		return "", fmt.Errorf("missing target in Extract()")
	}

	if ok, err := afero.Exists(lyt.FS, target); err != nil {
		return "", fmt.Errorf("check target-dir %q: %w", target, err)
	} else if ok {
		return fmt.Sprintf("[ok] target-dir %q exists", target), nil
	}

	parent := filepath.Dir(target)
	if noDir {
		parent = target
	}
	if err := lyt.FS.MkdirAll(parent, 0o755); err != nil {
		return "", fmt.Errorf("create parent for %q: %w", target, err)
	}

	if isTar(file) {
		if err := lyt.RunCommand("tar", "--no-same-owner", "-xf", file, "-C", parent); err != nil {
			return "", fmt.Errorf("tar -xf %q: %w", file, err)
		}

		return fmt.Sprintf("[do] target-dir %q has been extracted", target), nil
	}

	if strings.HasSuffix(file, ".zip") {
		if err := lyt.RunCommand("unzip", "-q", file, "-d", parent); err != nil {
			return "", fmt.Errorf("unzip %q: %w", file, err)
		}

		return fmt.Sprintf("[do] target-dir %q has been extracted", target), nil
	}

	return "", fmt.Errorf("unknown archive format for %q", file)
}

func isTar(name string) bool {
	return strings.HasSuffix(name, ".tar") ||
		strings.HasSuffix(name, ".tar.gz") ||
		strings.HasSuffix(name, ".tgz") ||
		strings.HasSuffix(name, ".tar.bz2") ||
		strings.HasSuffix(name, ".tar.xz") ||
		strings.HasSuffix(name, ".tar.zst")
}
