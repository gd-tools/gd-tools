package agent

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
)

func aptEnv() []string {
	return []string{
		"DEBIAN_FRONTEND=noninteractive",
		"NEEDRESTART_MODE=a",
		"APT_LISTCHANGES_FRONTEND=none",
	}
}

// AptUpdate runs apt-get update and checks for upgrade status.
func AptUpdate(lyt *layout.Layout) (string, int, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	if err := lyt.RunCommandEnv(aptEnv(), "apt-get", "update"); err != nil {
		return "", 0, fmt.Errorf("apt-get update failed: %w", err)
	}

	lines, err := lyt.OutputCommandEnv(aptEnv(), "apt-get", "-s", "upgrade")
	if err != nil {
		return "", 0, fmt.Errorf("apt-get -s upgrade failed: %w", err)
	}

	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, " upgraded, ") {
			count = parseUpgraded(line)
			break
		}
	}

	return "[ok] apt package lists are updated", count, nil
}

func parseUpgraded(summary string) int {
	fields := strings.Fields(summary)
	if len(fields) == 0 {
		return 0
	}

	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0
	}

	return n
}

// AptUpgrade runs apt-get upgrade -y.
func AptUpgrade(lyt *layout.Layout, count int) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	if count == 0 {
		return "[ok] no apt upgrade needed", nil
	}

	args := []string{
		"-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold",
		"-o", "APT::Get::Always-Include-Phased-Updates=true",
		"upgrade",
	}

	if err := lyt.RunCommandEnv(aptEnv(), "apt-get", args...); err != nil {
		return "", fmt.Errorf("apt-get upgrade failed: %w", err)
	}

	if count == 1 {
		return "[do] one apt package has been upgraded", nil
	}

	return fmt.Sprintf("[do] %d apt packages have been upgraded", count), nil
}

// AptInstall installs the given apt packages.
func AptInstall(lyt *layout.Layout, pkgs []string) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	if len(pkgs) == 0 {
		return "", fmt.Errorf("missing packages in AptInstall()")
	}

	args := []string{
		"-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold",
		"install",
	}
	args = append(args, pkgs...)

	if err := lyt.RunCommandEnv(aptEnv(), "apt-get", args...); err != nil {
		return "", fmt.Errorf("apt-get install failed: %w", err)
	}

	return fmt.Sprintf("[ok] %d apt packages are installed", len(pkgs)), nil
}

// AptDebian installs a .deb package from /var/gd-download.
func AptDebian(lyt *layout.Layout, debian string) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	if debian == "" {
		return "", fmt.Errorf("missing .deb package in AptDebian()")
	}

	pkg := lyt.DownloadsPath(debian)

	args := []string{
		"-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold",
		"install",
		pkg,
	}

	if err := lyt.RunCommandEnv(aptEnv(), "apt-get", args...); err != nil {
		return "", fmt.Errorf("apt-get install %s failed: %w", debian, err)
	}

	return fmt.Sprintf("[ok] apt package %q is installed", debian), nil
}
