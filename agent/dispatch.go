package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gd-tools/gd-tools/foundation"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// Dispatch executes all matching handlers.
func Dispatch(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if req == nil {
		return fmt.Errorf("missing Request in Dispatch()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in Dispatch()")
	}

	// ----------- Hello - this must be first -----------

	if req.Hello != "" {
		resp.Version = foundation.Version

		resp.AppReady = true
		dirs := []string{
			lyt.DataPath(),
			lyt.CaddySitesDir(),
		}
		for _, dir := range dirs {
			info, err := lyt.FS.Stat(dir)
			if err != nil || !info.IsDir() {
				resp.AppReady = false
				return nil
			}
		}
		info, err := lyt.FS.Stat(lyt.BinPath("bb.exec"))
		if err != nil || !info.Mode().IsRegular() {
			resp.AppReady = false
			return nil
		}

		return nil
	}

	// Serialize Seafile startup and resource reconciliation with other Seafile writes.
	if req.Seafile != nil && (!req.Seafile.VerifyHTTPS || req.Seafile.HasResources()) {
		seafileDeployMu.Lock()
		defer seafileDeployMu.Unlock()
	}

	// ----------- System - mandatory -----------

	if req.System != nil {
		if err := SystemHandler(lyt, req, resp); err != nil {
			return fmt.Errorf("system handler failed: %w", err)
		}
	}

	// ----------- SystemUser -----------

	if req.SystemUser != nil {
		status, userID, err := SystemUserHandler(lyt, *req.SystemUser)
		if err != nil {
			return err
		}
		resp.UserID = userID

		resp.Info(status)
	}

	// ----------- Directories -----------

	for _, dir := range req.Directories {
		status, err := DirectoryHandler(lyt, dir)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	if req.RestrictedDomains != nil {
		if err := deployReputation(lyt, req.RestrictedDomains); err != nil {
			return fmt.Errorf("deploy mail reputation: %w", err)
		}
	}

	// ----------- Files -----------

	for _, file := range req.Files {
		if isCaddyConfigPath(lyt, file.Path) {
			return fmt.Errorf("Caddy configuration must be sent with a Caddy reload request")
		}
		status, changed, err := FileHandler(lyt, file)
		if err != nil {
			return err
		}

		resp.Info(status)

		if !changed || file.Service == "" {
			continue
		}
		if !filepath.IsAbs(file.Service) {
			resp.Services.Ensure(file.Service)
			continue
		}

		path := file.Service

		if err := lyt.FS.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
		}

		f, err := lyt.FS.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return fmt.Errorf("touch %s: %w", path, err)
		}
		if err := f.Close(); err != nil {
			return err
		}

		now := time.Now()
		if err := lyt.FS.Chtimes(path, now, now); err != nil {
			return fmt.Errorf("chtimes %s: %w", path, err)
		}

		resp.Infof("[do] restart for %s has been requested", filepath.Base(path))
	}

	// ----------- Downloads -----------

	for _, download := range req.Downloads {
		status, err := DownloadHandler(lyt, download)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	// ----------- Debian package -----------

	if req.Debian != "" {
		status, err := AptDebian(lyt, req.Debian)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	// ----------- Docker container -----------

	if req.Compose != nil {
		status, err := ComposeHandler(lyt, req.Compose)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	// ----------- Dovecot credentials -----------

	if req.Credentials != nil {
		if err := CredentialsHandler(lyt, req, resp); err != nil {
			return err
		}
	}

	// ----------- Nextcloud instance -----------

	if req.Nextcloud != nil {
		status, err := NextcloudHandler(lyt, req.Nextcloud)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	// ----------- WordPress instance -----------

	if req.WordPress != nil {
		status, err := WordPressHandler(lyt, req.WordPress)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	if req.Seafile != nil {
		status, err := handleSeafile(lyt, req.Seafile)
		if err != nil {
			return err
		}

		resp.Info(status)
	}

	// ----------- Last but not least: Firewall -----------

	if req.Firewall.HasLines() {
		if err := FirewallHandler(lyt, req, resp); err != nil {
			return err
		}
	}

	return nil
}
