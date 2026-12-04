package agent

import (
	"fmt"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// DirectoryHandler creates a directory.
func DirectoryHandler(lyt *layout.Layout, dir protocol.Directory) (string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	var status string
	ownerGroup := dir.User + ":" + dir.Group

	var bld protocol.Builder

	if dir.Target != "" {
		return directoryExtract(lyt, dir)
	}

	_, err := lyt.FS.Stat(dir.Path)
	if err == nil {
		status = fmt.Sprintf("[ok] dir %q exists", dir.Path)
	} else {
		if err := lyt.FS.MkdirAll(dir.Path, dir.DirMode); err != nil {
			return "", err
		}
		status = fmt.Sprintf("[do] dir %q has been created", dir.Path)
	}

	if err := lyt.FS.Chmod(dir.Path, dir.DirMode); err != nil {
		return "", fmt.Errorf("chmod dir %q: %w", dir.Path, err)
	}

	if err := ChOwnGrp(lyt, dir.Path, dir.User, dir.Group); err != nil {
		return "", err
	}
	bld.Add(ownerGroup)

	if dir.Recursive {
		if err := Tree(lyt, dir.Path, ownerGroup, dir.DirMode, dir.FileMode); err != nil {
			return "", err
		}
		bld.Add("recursive")
	}

	return fmt.Sprintf("%s (%s)", status, bld.SortedComma()), nil
}

func directoryExtract(lyt *layout.Layout, dir protocol.Directory) (string, error) {
	ownerGroup := dir.User + ":" + dir.Group

	var bld protocol.Builder

	status, err := Extract(lyt, dir.Path, dir.Target, false)
	if err != nil {
		return "", err
	}

	if err := Tree(lyt, dir.Target, ownerGroup, dir.DirMode, dir.FileMode); err != nil {
		return "", err
	}
	bld.Add(ownerGroup)

	return fmt.Sprintf("%s (%s)", status, bld.SortedComma()), nil
}
