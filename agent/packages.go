package agent

import (
	"fmt"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func PackagesHandler(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if req == nil {
		return fmt.Errorf("missing Request in PackagesHandler()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in PackagesHandler()")
	}

	// ----------- Repos -----------

	for _, repo := range req.Repos {
		if status, err := InstallRepo(lyt, repo); err != nil {
			return err
		} else {
			resp.Info(status)
		}
	}

	// ----------- Apt update -----------

	// Prevent interactive package deployment.
	path := lyt.LibStatePath(protocol.SelectionsName)
	if err := lyt.RunCommand("debconf-set-selections", path); err != nil {
		return fmt.Errorf("debconf-set-selections %s: %w", path, err)
	}

	status, count, err := AptUpdate(lyt)
	if err != nil {
		return err
	} else {
		resp.Info(status)
	}

	if count > 0 && !req.Upgrade {
		prefix := fmt.Sprintf("%d packages need upgrade", count)
		if count == 1 {
			prefix = "one package needs upgrade"
		}
		resp.Breakpoint = fmt.Sprintf("%s - run command again with --upgrade", prefix)
		return nil
	}

	// ----------- Apt upgrade -----------

	if status, err := AptUpgrade(lyt, count); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	reboot := lyt.RunPath("reboot-required")
	if _, err := lyt.FS.Stat(reboot); err == nil {
		resp.Breakpoint = "reboot required - reboot server and repeat command"
		return nil
	}

	// ----------- Packages -----------

	if status, err = AptInstall(lyt, req.Packages); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	return nil
}
