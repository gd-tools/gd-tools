package agent

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	symLstat    = os.Lstat
	symReadlink = os.Readlink
	symRemove   = os.Remove
	symMkdirAll = os.MkdirAll
	symSymlink  = os.Symlink
)

// Symlink ensures that path is a symlink pointing to target.
func Symlink(target, path string) (string, bool, error) {
	if target == "" {
		return "", false, fmt.Errorf("missing target in Symlink()")
	}
	if path == "" {
		return "", false, fmt.Errorf("missing path in Symlink()")
	}

	action := "created"

	current, err := symReadlink(path)
	if err == nil {
		if current == target {
			return fmt.Sprintf("[ok] symlink %q is up to date", path), false, nil
		}
		if err := symRemove(path); err != nil {
			return "", false, fmt.Errorf("remove %s: %w", path, err)
		}
		action = "updated"
	} else {
		if _, err2 := symLstat(path); err2 == nil {
			if err := symRemove(path); err != nil {
				return "", false, fmt.Errorf("remove %s: %w", path, err)
			}
		} else if !os.IsNotExist(err2) {
			return "", false, fmt.Errorf("stat %s: %w", path, err2)
		}
	}

	dir := filepath.Dir(path)
	if err := symMkdirAll(dir, 0o755); err != nil {
		return "", false, fmt.Errorf("mkdir %s: %w", dir, err)
	}

	if err := symSymlink(target, path); err != nil {
		return "", false, fmt.Errorf("symlink %s -> %s: %w", path, target, err)
	}

	return fmt.Sprintf("[do] symlink %q has been %s", path, action), true, nil
}
