package agent

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

// InstallRepo writes the apt key and source file for one repository.
// The return message is intentionally stateful:
// - without emoji: a change was applied
// - with emoji: repository was already in the desired state
func InstallRepo(lyt *layout.Layout, repo protocol.Repo) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	changed := false

	keyringDir := lyt.EtcPath("apt", "keyrings")
	if err := lyt.FS.MkdirAll(keyringDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", keyringDir, err)
	}
	keyPath := filepath.Join(keyringDir, repo.Name+".asc")

	if ok, err := fileContentEqual(lyt.FS, keyPath, repo.Key); err != nil {
		return "", fmt.Errorf("read %s: %w", keyPath, err)
	} else if !ok {
		if err := afero.WriteFile(lyt.FS, keyPath, repo.Key, 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", keyPath, err)
		}
		changed = true
	}

	sourcesDir := lyt.EtcPath("apt", "sources.list.d")
	if err := lyt.FS.MkdirAll(sourcesDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", sourcesDir, err)
	}
	sourcePath := filepath.Join(sourcesDir, repo.Name+".sources")
	sourceData := []byte(repo.Source)

	if ok, err := fileContentEqual(lyt.FS, sourcePath, sourceData); err != nil {
		return "", fmt.Errorf("read %s: %w", sourcePath, err)
	} else if !ok {
		if err := afero.WriteFile(lyt.FS, sourcePath, sourceData, 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", sourcePath, err)
		}
		changed = true
	}

	if repo.Prefs != "" {
		prefsDir := lyt.EtcPath("apt", "preferences.d")
		if err := lyt.FS.MkdirAll(prefsDir, 0o755); err != nil {
			return "", fmt.Errorf("mkdir %s: %w", prefsDir, err)
		}
		prefsPath := filepath.Join(prefsDir, repo.Name)
		prefsData := []byte(repo.Prefs)

		if ok, err := fileContentEqual(lyt.FS, prefsPath, prefsData); err != nil {
			return "", fmt.Errorf("read %s: %w", prefsPath, err)
		} else if !ok {
			if err := afero.WriteFile(lyt.FS, prefsPath, prefsData, 0o644); err != nil {
				return "", fmt.Errorf("write %s: %w", prefsPath, err)
			}
			changed = true
		}
	}

	if changed {
		return fmt.Sprintf("[do] repo %q has been installed", repo.Name), nil
	}

	return fmt.Sprintf("[ok] repo %q is already installed", repo.Name), nil
}

func fileContentEqual(fs afero.Fs, path string, want []byte) (bool, error) {
	got, err := afero.ReadFile(fs, path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return bytes.Equal(got, want), nil
}
