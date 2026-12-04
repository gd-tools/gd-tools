package agent

import (
	"fmt"
	"path/filepath"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

func SystemHandler(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if req == nil {
		return fmt.Errorf("missing Request in SystemHandler()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in SystemHandler()")
	}

	// ----------- Startup -----------

	if status, err := SetHostname(lyt, req.System.Hostname); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	if status, err := SetTimezone(lyt, req.System.Timezone); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	if status, err := SetupSwap(lyt, req.System.SwapSize); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	if status, err := SetupSelections(lyt); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	// ----------- Repos -----------

	for _, repo := range req.System.Repos {
		if status, err := InstallRepo(lyt, repo); err != nil {
			return err
		} else {
			resp.Info(status)
		}
	}

	// ----------- Apt update -----------

	status, count, err := AptUpdate(lyt)
	if err != nil {
		return err
	} else {
		resp.Info(status)
	}

	if count > 0 && !req.System.Upgrade {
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

	path := lyt.RunPath("reboot-required")
	if _, err := lyt.FS.Stat(path); err == nil {
		resp.Breakpoint = "reboot required after package upgrade - reboot server and repeat"
		return nil
	}

	// ----------- Packages -----------

	if status, err = AptInstall(lyt, req.System.Packages); err != nil {
		return err
	} else {
		resp.Info(status)
	}

	// ----------- Ubuntu Pro -----------

	status, changed, err := SetUbuntuPro(lyt, req.System.UbuntuPro)
	if err != nil {
		return err
	}
	if changed {
		resp.Breakpoint = "Ubuntu Pro changed - run command again"
		return nil
	}
	resp.Info(status)

	// ----------- Mounts -----------

	fstab, err := ReadFstab(lyt)
	if err != nil {
		return err
	}
	fsUpdate := false

	for _, mount := range req.System.Mounts {
		_, masked, err := mount.Source()
		if err != nil {
			return err
		}

		if err := lyt.FS.MkdirAll(mount.Path, 0755); err != nil {
			return err
		}
		providerPoint, err := mount.BootstrapMountpoint()
		if err != nil {
			return err
		}
		if fstab.UpdateMountpoint(providerPoint, mount.Path) {
			resp.Infof("[do] %s should be mounted on %s", mount.Path, masked)
			fsUpdate = true
		} else {
			marker := filepath.Join(mount.Path, "lost+found")
			if exists, err := afero.Exists(lyt.FS, marker); err != nil {
				return err
			} else if exists {
				resp.Infof("[ok] %s is mounted on %s", mount.Path, masked)
			} else {
				resp.Infof("[do] %s will be mounted on %s", mount.Path, masked)
				resp.Breakpoint = "reboot required for mounting - reboot server and repeat"
			}
			return nil
		}
	}

	if fsUpdate {
		if err := WriteFstab(lyt, fstab); err != nil {
			return err
		}
		resp.Breakpoint = "reboot required after new mounts - reboot server and repeat"
	}

	return nil
}
