package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

const (
	timezoneFile  = "timezone"
	localtimeFile = "localtime"
	zoneInfoDir   = "/usr/share/zoneinfo"
)

var (
	tzStat     = os.Stat
	tzReadlink = os.Readlink
	tzRemove   = os.Remove
	tzMkdirAll = os.MkdirAll
	tzSymlink  = os.Symlink
)

// SetTimezone updates the system timezone if needed.
func SetTimezone(lyt *layout.Layout, name string) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if name = strings.TrimSpace(name); name == "" {
		return "", fmt.Errorf("missing timezone in SetTimezone()")
	}

	target := filepath.Join(zoneInfoDir, name)
	if _, err := tzStat(target); err != nil {
		return "", fmt.Errorf("stat %s: %w", target, err)
	}

	timezonePath := lyt.EtcPath(timezoneFile)
	localtimePath := lyt.EtcPath(localtimeFile)
	changed := false

	currentTZ, err := afero.ReadFile(lyt.FS, timezonePath)
	if err == nil {
		if strings.TrimSpace(string(currentTZ)) != name {
			if err := afero.WriteFile(lyt.FS, timezonePath, []byte(name+"\n"), 0o644); err != nil {
				return "", fmt.Errorf("write %s: %w", timezonePath, err)
			}
			changed = true
		}
	} else if os.IsNotExist(err) {
		if err := afero.WriteFile(lyt.FS, timezonePath, []byte(name+"\n"), 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", timezonePath, err)
		}
		changed = true
	} else {
		return "", fmt.Errorf("read %s: %w", timezonePath, err)
	}

	current, err := tzReadlink(localtimePath)
	if err == nil {
		if current != target {
			if err := tzRemove(localtimePath); err != nil {
				return "", fmt.Errorf("remove %s: %w", localtimePath, err)
			}
			if err := tzSymlink(target, localtimePath); err != nil {
				return "", fmt.Errorf("symlink %s -> %s: %w", localtimePath, target, err)
			}
			changed = true
		}
	} else if os.IsNotExist(err) {
		if err := tzSymlink(target, localtimePath); err != nil {
			return "", fmt.Errorf("symlink %s -> %s: %w", localtimePath, target, err)
		}
		changed = true
	} else {
		return "", fmt.Errorf("readlink %s: %w", localtimePath, err)
	}

	if changed {
		if err := lyt.RunCommand("timedatectl", "set-timezone", name); err != nil {
			return "", fmt.Errorf("timedatectl set-timezone %q: %w", name, err)
		}
		return fmt.Sprintf("[do] timezone has been updated to: %s", name), nil
	}

	return fmt.Sprintf("[ok] timezone %s is up to date", name), nil
}
