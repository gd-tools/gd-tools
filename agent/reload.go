package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type ServiceRunner struct {
	Layout *layout.Layout
}

func (r ServiceRunner) Run(name string, args ...string) error {
	lyt := r.Layout
	if lyt == nil {
		lyt = layout.Prod()
	}
	out, err := lyt.OutputCommandRaw(name, args...)
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}

	return nil
}

func serviceValidate(name string, runner ServiceRunner) error {
	switch name {
	case "postfix":
		return runner.Run("postfix", "check")

	case "dovecot":
		return runner.Run("doveconf")

	case "rspamd":
		return runner.Run("rspamadm", "configtest")

	}

	return nil
}

// HandleReload verifies, enables, and reloads services.
func HandleReload(ctx context.Context, lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if req == nil {
		return fmt.Errorf("missing Request in HandleReload()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in HandleReload()")
	}

	if lyt == nil {
		lyt = layout.Prod()
	}
	var caddy bool
	var services []protocol.Service
	for _, svc := range req.Reload.Services {
		if svc.Name == "caddy" {
			caddy = true
		} else {
			services = append(services, svc)
		}
	}
	if !caddy && len(req.Files) > 0 {
		return fmt.Errorf("reload request contains files without Caddy activation")
	}
	if caddy {
		if err := checkNewCaddySites(ctx, lyt, req.Files, resp); err != nil || resp.DNSPending != "" {
			return err
		}
	}
	if len(services) > 0 {
		if err := reloadServices(lyt, services, resp); err != nil {
			return err
		}
	}
	if caddy {
		return applyCaddy(ctx, lyt, req.Files, resp)
	}
	return nil
}

func reloadServices(lyt *layout.Layout, services []protocol.Service, resp *protocol.Response) error {
	runner := ServiceRunner{Layout: lyt}

	if err := protocol.DaemonReload(runner); err != nil {
		return fmt.Errorf("systemctl daemon-reload failed: %w", err)
	}

	for _, svc := range services {
		if err := serviceValidate(svc.Name, runner); err != nil {
			return fmt.Errorf("%s test failed: %w", svc.Name, err)
		}
	}

	for _, svc := range services {
		if err := svc.EnableNow(runner); err != nil {
			return fmt.Errorf("%s enable failed: %w", svc.Name, err)
		}
	}

	for _, svc := range services {
		action, err := svc.ReloadOrRestart(runner)
		if err != nil {
			return fmt.Errorf("%s reload/restart failed: %w", svc.Name, err)
		}

		resp.Infof("[do] service %q has been %s", svc.Name, action)
	}

	return nil
}
