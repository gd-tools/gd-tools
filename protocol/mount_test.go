package protocol

import (
	"strings"
	"testing"
)

func TestMountPaths(t *testing.T) {
	mnt := Mount{Backend: " hetzner ", Volume: " 42 ", Path: "/example"}
	path, masked, err := mnt.Source()
	if err != nil || path != "/dev/disk/by-id/scsi-0HC_Volume_42" || masked != "/dev/disk/by-id/scsi-0HC_Volume_XXXXX" {
		t.Errorf("Source = %q, %q, %v", path, masked, err)
	}
	if got, err := mnt.BootstrapMountpoint(); err != nil || got != "/mnt/HC_Volume_42" {
		t.Errorf("BootstrapMountpoint = %q, %v", got, err)
	}
	for _, tc := range []struct {
		mnt  Mount
		want string
	}{
		{Mount{Backend: "hetzner", Volume: " "}, "missing hetzner volume id"},
		{Mount{Backend: "unknown"}, "unsupported mount provider"},
	} {
		if _, _, err := tc.mnt.Source(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Source error = %v", err)
		}
		if _, err := tc.mnt.BootstrapMountpoint(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("BootstrapMountpoint error = %v", err)
		}
	}
}
