package agent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/spf13/afero"
)

// Concurrent agent requests share the same on-disk configuration and Caddy service.
var caddyMu sync.Mutex

func isCaddyConfigPath(lyt *layout.Layout, path string) bool {
	path = filepath.Clean(path)
	return path == lyt.EtcPath("caddy", "Caddyfile") ||
		filepath.Dir(path) == lyt.CaddySitesDir() && filepath.Ext(path) == ".caddy" &&
			!strings.HasPrefix(filepath.Base(path), ".")
}

func applyCaddy(ctx context.Context, lyt *layout.Layout, files []protocol.File, resp *protocol.Response) error {
	caddyMu.Lock()
	defer caddyMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	main := lyt.EtcPath("caddy", "Caddyfile")
	var changed []protocol.File
	seen := make(map[string]bool)
	for _, file := range files {
		if file.Task != protocol.FileTaskWrite || file.Service != "caddy" || !isCaddyConfigPath(lyt, file.Path) ||
			file.Path != filepath.Clean(file.Path) || file.Mode != 0o644 || seen[file.Path] {
			return fmt.Errorf("invalid Caddy configuration file %q", file.Path)
		}
		seen[file.Path] = true
		old, err := lyt.ReadFile(file.Path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read Caddy configuration %s: %w", file.Path, err)
		}
		if err != nil || !bytes.Equal(old, file.Content) {
			changed = append(changed, file)
		}
	}

	runner := ServiceRunner{Layout: lyt}
	if len(changed) != 0 {
		// Publish sites first and the main config last. Validate every possible
		// on-disk prefix before writing anything, including after a crash.
		slices.SortStableFunc(changed, func(a, b protocol.File) int {
			if a.Path == b.Path {
				return 0
			}
			if a.Path == main {
				return 1
			}
			if b.Path == main {
				return -1
			}
			return strings.Compare(a.Path, b.Path)
		})
		if err := validateCaddyChanges(lyt, runner, main, changed); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, file := range changed {
			if err := publishCaddyFile(lyt, file); err != nil {
				return err
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	out, err := lyt.OutputCommandRaw("systemctl", "show", "--property=ActiveState", "--value", "caddy")
	if err != nil {
		return fmt.Errorf("read Caddy service state: %w: %s", err, strings.TrimSpace(out))
	}
	switch state := strings.TrimSpace(out); state {
	case "active":
		// The package ExecReload uses --force. The native CLI skips applying
		// identical configurations and reports failures synchronously.
		if err := runner.Run("caddy", "reload", "--config", main, "--adapter", "caddyfile"); err != nil {
			return fmt.Errorf("activate saved Caddy configuration: %w", err)
		}
	case "inactive", "failed":
		if err := runner.Run("caddy", "validate", "--config", main, "--adapter", "caddyfile"); err != nil {
			return fmt.Errorf("validate saved Caddy configuration before start: %w", err)
		}
		if err := runner.Run("systemctl", "enable", "--now", "caddy"); err != nil {
			return fmt.Errorf("start Caddy: %w", err)
		}
	default:
		return fmt.Errorf("Caddy service state is %q", state)
	}
	resp.Info("[ok] Caddy configuration is active locally")
	return nil
}

func validateCaddyChanges(lyt *layout.Layout, runner ServiceRunner, main string, changed []protocol.File) (retErr error) {
	root := filepath.Dir(main)
	if err := lyt.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("prepare Caddy configuration directory: %w", err)
	}
	// A sibling tree keeps relative paths within the config directory and
	// paths relative to its parent intact. No staged file is imported live.
	stage, err := afero.TempDir(lyt.FS, filepath.Dir(root), ".gd-tools-caddy-")
	if err != nil {
		return fmt.Errorf("stage Caddy configuration: %w", err)
	}
	defer func() {
		if err := lyt.FS.RemoveAll(stage); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("remove staged Caddy configuration: %w", err))
		}
	}()

	if err := copyCaddyTree(lyt, root, stage); err != nil {
		return err
	}

	stagedMain := filepath.Join(stage, filepath.Base(main))
	for _, file := range changed {
		rel, err := filepath.Rel(root, file.Path)
		if err != nil {
			return err
		}
		staged := filepath.Join(stage, rel)
		if _, err := resource.SaveFileMode(lyt.FS, staged, file.Content, 0o600); err != nil {
			return err
		}
		exists, err := lyt.Exists(stagedMain)
		if err != nil {
			return err
		}
		if !exists {
			// A new site remains outside any startup configuration until
			// the initial Caddyfile has been published.
			continue
		}
		if err := runner.Run("caddy", "validate", "--config", stagedMain, "--adapter", "caddyfile"); err != nil {
			return fmt.Errorf("validate Caddy configuration with %s: %w", rel, err)
		}
	}
	exists, err := lyt.Exists(stagedMain)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("missing Caddyfile for validation")
	}
	return nil
}

func copyCaddyTree(lyt *layout.Layout, source, target string) error {
	return afero.Walk(lyt.FS, source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(target, rel)
		if info.IsDir() {
			return lyt.MkdirAll(dest, 0o700)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot safely stage non-regular Caddy configuration file %s", path)
		}
		data, err := lyt.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read Caddy configuration file %s: %w", path, err)
		}
		return lyt.WriteFile(dest, data, 0o600)
	})
}

func publishCaddyFile(lyt *layout.Layout, file protocol.File) error {
	if err := lyt.MkdirAll(filepath.Dir(file.Path), 0o755); err != nil {
		return fmt.Errorf("prepare directory for Caddy configuration %s: %w", file.Path, err)
	}
	if file.Backup {
		backup := file.Path + ".bak"
		exists, err := lyt.Exists(backup)
		if err != nil {
			return err
		}
		if !exists {
			data, err := lyt.ReadFile(file.Path)
			if err == nil {
				if _, err := resource.SaveFile(lyt.FS, backup, data); err != nil {
					return err
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	if _, err := resource.SaveFileMode(lyt.FS, file.Path, file.Content, file.Mode); err != nil {
		return fmt.Errorf("publish Caddy configuration %s: %w", file.Path, err)
	}
	return nil
}
