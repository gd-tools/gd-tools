package agent

import (
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// ComposeHandler pulls/builds and starts Docker containers.
func ComposeHandler(lyt *layout.Layout, cmp *protocol.Compose) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if cmp == nil {
		return nil, fmt.Errorf("missing Compose in ComposeHandler()")
	}
	if cmp.Path == "" {
		return nil, fmt.Errorf("missing Path in ComposeHandler()")
	}

	policy := "missing"
	if cmp.Pull {
		policy = "always"
	}

	args := []string{
		"compose", "up",
		"--pull", policy,
		"--wait",
		"--wait-timeout", "180",
	}

	if cmp.Build {
		args = append(args, "--build")
	}

	out, err := lyt.OutputCommandRawDir(cmp.Path, "docker", args...)
	if err != nil {
		return nil, fmt.Errorf("docker compose up: %w: %s",
			err, strings.TrimSpace(out))
	}

	msg := fmt.Sprintf("[ok] Docker Compose %q is running", cmp.Path)
	return []string{msg}, nil
}
