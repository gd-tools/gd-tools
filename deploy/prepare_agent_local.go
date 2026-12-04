//go:build !embedagent

package deploy

import (
	"fmt"
	"os"
	"path/filepath"
)

func bootstrapAgentBinary() ([]byte, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("determine gdt executable: %w", err)
	}

	path := filepath.Join(filepath.Dir(self), "gd-tools")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read bootstrap agent %s: %w", path, err)
	}
	return data, nil
}
