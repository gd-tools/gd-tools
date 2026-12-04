package agent

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

// Copy ensures that target contains the same data as source and has mode.
func Copy(lyt *layout.Layout, source, target string, mode os.FileMode) (string, bool, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if source == "" {
		return "", false, fmt.Errorf("missing source in Copy()")
	}
	if target == "" {
		return "", false, fmt.Errorf("missing target in Copy()")
	}

	sourceData, err := afero.ReadFile(lyt.FS, source)
	if err != nil {
		return "", false, fmt.Errorf("read %s: %w", source, err)
	}

	targetData, err := afero.ReadFile(lyt.FS, target)
	if err == nil {
		info, err := lyt.FS.Stat(target)
		if err != nil {
			return "", false, fmt.Errorf("stat %s: %w", target, err)
		}

		if bytes.Equal(sourceData, targetData) && info.Mode().Perm() == mode.Perm() {
			return fmt.Sprintf("[ok] copy %q is up to date", target), false, nil
		}
	} else if !os.IsNotExist(err) {
		return "", false, fmt.Errorf("read %s: %w", target, err)
	}

	if err := lyt.FS.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", false, fmt.Errorf("mkdir %s: %w", filepath.Dir(target), err)
	}

	action := "created"
	if _, err := lyt.FS.Stat(target); err == nil {
		action = "updated"
	}

	if err := afero.WriteFile(lyt.FS, target, sourceData, mode); err != nil {
		return "", false, fmt.Errorf("write %s: %w", target, err)
	}

	if err := lyt.FS.Chmod(target, mode); err != nil {
		return "", false, fmt.Errorf("chmod %s: %w", target, err)
	}

	return fmt.Sprintf("[do] copy %q has been %s", target, action), true, nil
}
