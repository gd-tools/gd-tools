package agent

import (
	"fmt"
	"io/fs"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

// Tree recursively sets owner, group and modes below target.
func Tree(lyt *layout.Layout, target, ownerGroup string, dirMode, fileMode fs.FileMode) error {
	if target == "" {
		return fmt.Errorf("missing target in Tree()")
	}
	if ownerGroup == "" {
		return fmt.Errorf("missing ownerGroup in Tree()")
	}

	exists, err := afero.Exists(lyt.FS, target)
	if err != nil {
		return fmt.Errorf("check target %q: %w", target, err)
	}
	if !exists {
		return fmt.Errorf("target %q does not exist", target)
	}

	if err := afero.Walk(lyt.FS, target, func(path string, info fs.FileInfo, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %q: %w", path, walkErr)
		}

		if info.IsDir() {
			if err := lyt.FS.Chmod(path, dirMode); err != nil {
				return fmt.Errorf("chmod dir %q: %w", path, err)
			}
			return nil
		}

		if info.Mode().IsRegular() {
			if err := lyt.FS.Chmod(path, fileMode); err != nil {
				return fmt.Errorf("chmod file %q: %w", path, err)
			}
		}

		return nil
	}); err != nil {
		return err
	}

	if err := lyt.RunCommand("chown", "-R", ownerGroup, target); err != nil {
		return fmt.Errorf("chown -R %s %q: %w", ownerGroup, target, err)
	}

	return nil
}
