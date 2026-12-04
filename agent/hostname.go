package agent

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

const (
	hostnameFile = "hostname"
)

var (
	osHostname = os.Hostname
)

// SetHostname updates the system hostname if needed.
func SetHostname(lyt *layout.Layout, name string) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if name = strings.TrimSpace(name); name == "" {
		return "", fmt.Errorf("missing hostname in SetHostname()")
	}

	path := lyt.EtcPath(hostnameFile)
	wanted := []byte(name + "\n")
	changed := false

	currentFile, err := afero.ReadFile(lyt.FS, path)
	if err == nil {
		if !bytes.Equal(currentFile, wanted) {
			if err := afero.WriteFile(lyt.FS, path, wanted, 0o644); err != nil {
				return "", fmt.Errorf("write %s: %w", path, err)
			}
			changed = true
		}
	} else if os.IsNotExist(err) {
		if err := afero.WriteFile(lyt.FS, path, wanted, 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", path, err)
		}
		changed = true
	} else {
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	current, err := osHostname()
	if err != nil || strings.TrimSpace(current) != name {
		if err := lyt.RunCommand("hostnamectl", "set-hostname", name); err != nil {
			return "", fmt.Errorf("hostnamectl set-hostname %q: %w", name, err)
		}
		changed = true
	}

	if changed {
		return fmt.Sprintf("[do] hostname has been updated to: %s", name), nil
	}

	return fmt.Sprintf("[ok] hostname %s is up to date", name), nil
}
