package protocol

import (
	"fmt"
	"strings"
)

// Mount describes a storage volume managed by gd-tools.
type Mount struct {
	Backend string `json:"backend"` // e.g. "hetzner"
	Volume  string `json:"volume"`  // provider-specific volume identifier
	Path    string `json:"path"`    // e.g. "/var/gd-tools"
}

// Source returns the stable source path for the mount.
func (mnt Mount) Source() (string, string, error) {
	switch strings.TrimSpace(mnt.Backend) {
	case "hetzner":
		if strings.TrimSpace(mnt.Volume) == "" {
			return "", "", fmt.Errorf("missing hetzner volume id")
		}

		common := "/dev/disk/by-id/scsi-0HC_Volume_"
		source := common + strings.TrimSpace(mnt.Volume)
		masked := common + "XXXXX"
		return source, masked, nil
	}

	return "", "", fmt.Errorf("unsupported mount provider %q", mnt.Backend)
}

// BootstrapMountpoint returns the default provider mount path before gd-tools remaps it.
func (mnt Mount) BootstrapMountpoint() (string, error) {
	switch strings.TrimSpace(mnt.Backend) {
	case "hetzner":
		if strings.TrimSpace(mnt.Volume) == "" {
			return "", fmt.Errorf("missing hetzner volume id")
		}
		return "/mnt/HC_Volume_" + strings.TrimSpace(mnt.Volume), nil
	}

	return "", fmt.Errorf("unsupported mount provider %q", mnt.Backend)
}
