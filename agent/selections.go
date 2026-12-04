package agent

import (
	"fmt"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// SetupSelections prepares apt for interactive use.
func SetupSelections(lyt *layout.Layout) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	path := lyt.LibStatePath(protocol.SelectionsName)

	if err := lyt.RunCommand("debconf-set-selections", path); err != nil {
		return "", fmt.Errorf("debconf-set-selections %s: %w", path, err)
	}

	return fmt.Sprintf("[ok] %s is ready for installation", path), nil
}
