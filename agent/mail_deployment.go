package agent

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// mailActivationMu serializes deployment boundaries with certificate and service maintenance.
var mailActivationMu sync.Mutex

func mailConfiguringPath(lyt *layout.Layout) string {
	return lyt.LibStatePath("mail-configuring")
}

func handleMailDeployment(ctx context.Context, lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	mailActivationMu.Lock()
	defer mailActivationMu.Unlock()

	path := mailConfiguringPath(lyt)
	configuring, err := lyt.Exists(path)
	if err != nil {
		return fmt.Errorf("check mail deployment: %w", err)
	}

	switch req.MailDeployment {
	case protocol.MailDeploymentBegin:
		if configuring {
			return nil
		}
		if err := lyt.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("prepare mail deployment state: %w", err)
		}
		if err := lyt.WriteFile(path, nil, 0o600); err != nil {
			return fmt.Errorf("hold mail activation: %w", err)
		}
	case protocol.MailDeploymentCommit:
		if !configuring {
			return fmt.Errorf("no mail configuration transfer to commit")
		}
		if len(req.Reload.Services) > 0 {
			if err := HandleReload(ctx, lyt, req, resp); err != nil || resp.DNSPending != "" {
				return err
			}
		}
		if err := lyt.Remove(path); err != nil {
			return fmt.Errorf("release mail activation: %w", err)
		}
		resp.Info("[do] Mail activation will complete after the required certificates are available.")
	default:
		return fmt.Errorf("invalid mail deployment phase %q", req.MailDeployment)
	}

	return nil
}
