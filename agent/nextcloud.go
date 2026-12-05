package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func NextcloudHandler(lyt *layout.Layout, nxt *protocol.Nextcloud) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if nxt == nil {
		return nil, fmt.Errorf("missing Nextcloud in NextcloudHandler()")
	}
	if nxt.FQDN == "" {
		return nil, fmt.Errorf("missing FQDN in NextcloudHandler()")
	}

	nextcloudReconcileMu.Lock()
	if nextcloudReconciles[nxt.FQDN] {
		nextcloudReconcileMu.Unlock()
		return nil, fmt.Errorf("Nextcloud %s: another reconciliation is running", nxt.FQDN)
	}
	nextcloudReconciles[nxt.FQDN] = true
	nextcloudReconcileMu.Unlock()
	defer func() {
		nextcloudReconcileMu.Lock()
		delete(nextcloudReconciles, nxt.FQDN)
		nextcloudReconcileMu.Unlock()
	}()

	if nxt.Settings == nil {
		return nil, fmt.Errorf("missing desired settings for Nextcloud %s", nxt.FQDN)
	}
	cfg := *nxt.Settings

	if cfg.InstanceID == "" || cfg.Salt == "" || cfg.Secret == "" {
		return nil, fmt.Errorf("incomplete desired instance identity for Nextcloud %s", nxt.FQDN)
	}

	ctx, cancel := context.WithTimeout(context.Background(), protocol.NextcloudReconcileTimeout)
	defer cancel()
	status, err := reconcileNextcloud(ctx, lyt, nxt, cfg)
	if err != nil {
		return nil, fmt.Errorf("Nextcloud %s: %w", nxt.FQDN, err)
	}
	return status, nil
}

var (
	nextcloudReconcileMu sync.Mutex
	nextcloudReconciles  = make(map[string]bool)
)

func nextcloudExec(ctx context.Context, lyt *layout.Layout, fqdn string, input io.Reader, args ...string) (string, error) {
	cmd := append([]string{"compose", "exec", "-T", "-u", "www-data", "app"}, args...)
	return lyt.OutputCommandRawDirContext(ctx, lyt.DataPath(fqdn), input, "docker", cmd...)
}

func nextcloudOCC(ctx context.Context, lyt *layout.Layout, fqdn string, args ...string) (string, error) {
	return nextcloudOCCWithPassword(ctx, lyt, fqdn, "", args...)
}

func nextcloudOCCWithPassword(ctx context.Context, lyt *layout.Layout, fqdn, password string, args ...string) (string, error) {
	command := append([]string{"--no-interaction"}, args...)
	if password != "" {
		command = append([]string{"--password-input", password}, command...)
	}
	input, err := json.Marshal(command)
	if err != nil {
		return "", fmt.Errorf("encode occ arguments: %w", err)
	}
	output, err := nextcloudExec(ctx, lyt, fqdn, bytes.NewReader(input), "php", "/etc/gd-tools/occ.php")
	if ctx.Err() != nil {
		return "", fmt.Errorf("occ %s: %w", args[0], ctx.Err())
	}
	if err != nil {
		// Native diagnostics can contain configuration credentials and command arguments.
		return "", fmt.Errorf("occ %s failed; check the Nextcloud logs", args[0])
	}
	return output, nil
}
