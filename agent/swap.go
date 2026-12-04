package agent

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
)

const (
	swapFile = "/swap.img"
)

var (
	swapExecCommand = exec.Command
)

// SetupSwap ensures that the configured swap file exists, is active and is
// listed in /etc/fstab. Empty size or "0" is a no-op.
func SetupSwap(lyt *layout.Layout, size string) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if size = strings.TrimSpace(size); size == "" || size == "0" {
		return "[ok] no swap requested", nil
	}

	out, err := swapOutput("swapon", "--show")
	if err == nil && strings.Contains(string(out), swapFile) {
		return fmt.Sprintf("[ok] %s swap is active", size), nil
	}

	if err := swapRun("fallocate", "-l", size, swapFile); err != nil {
		return "", fmt.Errorf("create swapfile %q with %s failed: %w", swapFile, size, err)
	}
	if err := os.Chmod(swapFile, 0o600); err != nil {
		return "", fmt.Errorf("chmod %s: %w", swapFile, err)
	}
	if err := swapRun("mkswap", swapFile); err != nil {
		return "", fmt.Errorf("mkswap %s: %w", swapFile, err)
	}
	if err := swapRun("swapon", swapFile); err != nil {
		return "", fmt.Errorf("swapon %s: %w", swapFile, err)
	}

	fstab, err := ReadFstab(lyt)
	if err != nil {
		return "", err
	}

	fstabLine := FstabLine{
		Device:  swapFile,
		Point:   "none",
		VfsType: "swap",
		MntOps:  "sw",
		Freq:    "0",
		PassNo:  "0",
	}

	if fstab.EnsureLine(fstabLine) {
		if err := WriteFstab(lyt, fstab); err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("[do] %s swap has been installed", size), nil
}

func swapRun(name string, args ...string) error {
	cmd := swapExecCommand(name, args...)
	return cmd.Run()
}

func swapOutput(name string, args ...string) ([]byte, error) {
	cmd := swapExecCommand(name, args...)
	return cmd.Output()
}
