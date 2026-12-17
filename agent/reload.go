package agent

import (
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

	case "caddy":
		return runner.Run("caddy", "validate",
			"--config", "/etc/caddy/Caddyfile",
			"--adapter", "caddyfile")
	}

	return nil
}

// HandleReload verifies, enables, and reloads services.
func HandleReload(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if req == nil {
		return fmt.Errorf("missing Request in HandleReload()")
	}
	if resp == nil {
		return fmt.Errorf("missing Response in HandleReload()")
	}

	if lyt == nil {
		lyt = layout.Prod()
	}

	services := req.Reload.Services
	if len(services) == 0 {
		return nil
	}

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
