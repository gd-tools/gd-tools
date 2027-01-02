package agent

import (
	"bytes"
	"fmt"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

// FileHandler executes a file task.
func FileHandler(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	switch file.Task {
	case protocol.FileTaskTouch:
		return handleFileTouch(lyt, file)
	case protocol.FileTaskWrite:
		return handleFileWrite(lyt, file)
	case protocol.FileTaskMeta:
		return handleFileMeta(lyt, file)
	case protocol.FileTaskCopy:
		return handleFileCopy(lyt, file)
	case protocol.FileTaskSymlink:
		return handleFileSymlink(lyt, file)
	case protocol.FileTaskPostmap:
		return handleFilePostmap(lyt, file)
	case protocol.FileTaskService:
		return handleFileService(lyt, file)
	case protocol.FileTaskDocker:
		return handleFileDocker(lyt, file)
	}

	return "", false, fmt.Errorf("unsupported file task %q", file.Task)
}

func handleFileTouch(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	dir := filepath.Dir(file.Path)
	if err := lyt.FS.MkdirAll(dir, 0o755); err != nil {
		return "", false, fmt.Errorf("mkdir %q: %w", dir, err)
	}

	exists, err := afero.Exists(lyt.FS, file.Path)
	if err != nil {
		return "", false, fmt.Errorf("stat %q: %w", file.Path, err)
	}

	if !exists {
		if err := afero.WriteFile(lyt.FS, file.Path, nil, file.Mode); err != nil {
			return "", false, fmt.Errorf("touch %q: %w", file.Path, err)
		}

		if err := ChOwnGrp(lyt, file.Path, file.User, file.Group); err != nil {
			return "", false, err
		}

		return fmt.Sprintf("[do] file %q has been touched", file.Path), true, nil
	}

	if err := lyt.FS.Chmod(file.Path, file.Mode); err != nil {
		return "", false, fmt.Errorf("chmod %q: %w", file.Path, err)
	}

	if err := ChOwnGrp(lyt, file.Path, file.User, file.Group); err != nil {
		return "", false, err
	}

	return fmt.Sprintf("[ok] file %q exists", file.Path), false, nil
}

func handleFileWrite(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	dir := filepath.Dir(file.Path)
	if err := lyt.FS.MkdirAll(dir, 0o755); err != nil {
		return "", false, fmt.Errorf("mkdir %q: %w", dir, err)
	}

	exists, err := afero.Exists(lyt.FS, file.Path)
	if err != nil {
		return "", false, fmt.Errorf("stat %q: %w", file.Path, err)
	}

	action := "created"
	if exists {
		action = "updated"

		current, err := afero.ReadFile(lyt.FS, file.Path)
		if err != nil {
			return "", false, fmt.Errorf("read %q: %w", file.Path, err)
		}

		if bytes.Equal(current, file.Content) {
			if err := lyt.FS.Chmod(file.Path, file.Mode); err != nil {
				return "", false, fmt.Errorf("chmod %q: %w", file.Path, err)
			}
			if err := ChOwnGrp(lyt, file.Path, file.User, file.Group); err != nil {
				return "", false, err
			}
			return fmt.Sprintf("[ok] file %q is up to date", file.Path), false, nil
		}

		if file.Backup {
			backupPath := file.Path + ".bak"
			hasBackup, err := afero.Exists(lyt.FS, backupPath)
			if err != nil {
				return "", false, fmt.Errorf("stat backup %q: %w", backupPath, err)
			}
			if !hasBackup {
				if err := afero.WriteFile(lyt.FS, backupPath, current, 0o600); err != nil {
					return "", false, fmt.Errorf("write backup %q: %w", backupPath, err)
				}
			}
		}
	}

	if err := afero.WriteFile(lyt.FS, file.Path, file.Content, file.Mode); err != nil {
		return "", false, fmt.Errorf("write %q: %w", file.Path, err)
	}

	if err := ChOwnGrp(lyt, file.Path, file.User, file.Group); err != nil {
		return "", false, err
	}

	return fmt.Sprintf("[do] file %q has been %s", file.Path, action), true, nil
}

func handleFileMeta(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	exists, err := afero.Exists(lyt.FS, file.Path)
	if err != nil {
		return "", false, fmt.Errorf("stat %q: %w", file.Path, err)
	}
	if !exists {
		return "", false, fmt.Errorf("file %q not found", file.Path)
	}

	if err := lyt.FS.Chmod(file.Path, file.Mode); err != nil {
		return "", false, err
	}

	if err := ChOwnGrp(lyt, file.Path, file.User, file.Group); err != nil {
		return "", false, err
	}

	return fmt.Sprintf("[ok] file %q metadata are up to date", file.Path), false, nil
}

func handleFileCopy(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	return Copy(lyt, file.Path, file.Target, file.Mode)
}

func handleFileSymlink(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	dir := filepath.Dir(file.Path)
	if err := lyt.FS.MkdirAll(dir, 0o755); err != nil {
		return "", false, fmt.Errorf("mkdir %q: %w", dir, err)
	}

	return Symlink(file.Target, file.Path)
}

// handleFilePostmap rebuilds the Postfix lookup database when its source changes or the database is missing.
func handleFilePostmap(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	dbPath := file.Path + ".db"

	_, changed, err := handleFileWrite(lyt, file)
	if err != nil {
		return "", false, err
	}

	exists, err := afero.Exists(lyt.FS, dbPath)
	if err != nil {
		return "", false, fmt.Errorf("failed to stat %q: %w", dbPath, err)
	}

	if changed || !exists {
		if err := lyt.RunCommand("postmap", file.Path); err != nil {
			return "", false, fmt.Errorf("failed to postmap %s: %w", file.Path, err)
		}
		if err := ChOwnGrp(lyt, dbPath, file.User, file.Group); err != nil {
			return "", false, err
		}
		if err := lyt.FS.Chmod(dbPath, file.Mode); err != nil {
			return "", false, fmt.Errorf("failed to chmod %q: %w", dbPath, err)
		}
		return fmt.Sprintf("[do] file %q has been postmapped", file.Path), true, nil
	}

	return fmt.Sprintf("[ok] postmap %q is up to date", file.Path), false, nil
}

func handleFileService(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	_, changed, err := handleFileWrite(lyt, file)
	if err != nil {
		return "", false, err
	}
	service := filepath.Base(file.Path)

	if changed {
		if err := lyt.RunCommand("systemctl", "daemon-reload"); err != nil {
			return "", false, fmt.Errorf("failed to daemon-reload for %q: %w", service, err)
		}
	}

	if err := lyt.RunCommand("systemctl", "enable", service, "--now"); err != nil {
		return "", false, fmt.Errorf("failed to enable %s: %w", file.Path, err)
	}

	if changed {
		return fmt.Sprintf("[do] service %q has been enabled", service), true, nil
	}

	return fmt.Sprintf("[ok] service %q is active", service), false, nil
}

func handleFileDocker(lyt *layout.Layout, file protocol.File) (string, bool, error) {
	var args []string

	switch file.Policy {
	case "build":
		args = []string{
			"build",
			"-t", file.Target,
			"-f", file.Path,
			filepath.Dir(file.Path),
		}
	case "never", "missing", "always":
		args = []string{
			"compose",
			"--env-file", filepath.Join(filepath.Dir(file.Path), ".env"),
			"-f", file.Path,
			"up",
			"--pull", file.Policy,
			"--wait",
			"--wait-timeout", "180",
		}
	default:
		return "", false, fmt.Errorf("invalid Docker policy %q for project %q", file.Policy, file.Path)
	}

	_, changed, err := handleFileWrite(lyt, file)
	if err != nil {
		return "", false, err
	}

	if err := lyt.RunCommand("docker", args...); err != nil {
		return "", false, fmt.Errorf("failed to start Docker project %q: %w", file.Path, err)
	}

	var status string
	if file.Policy == "build" {
		status = fmt.Sprintf("[ok] Docker image %q is available", file.Target)
	} else if changed {
		status = fmt.Sprintf("[do] Docker project %q has been configured", file.Path)
	} else {
		status = fmt.Sprintf("[ok] Docker project %q is running", file.Path)
	}

	return status, changed, nil
}
