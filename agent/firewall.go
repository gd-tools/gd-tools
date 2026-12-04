package agent

import (
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

func FirewallHandler(lyt *layout.Layout, req *protocol.Request, resp *protocol.Response) error {
	if req.Firewall.IsEmpty() {
		return nil
	}

	for _, rule := range req.Firewall.Lines() {
		args := append([]string{"allow"}, strings.Fields(rule)...)
		allow, err := lyt.OutputCommandRaw("ufw", args...)
		if err != nil {
			return err
		}

		if strings.Contains(allow, "existing rule") {
			resp.Infof("[ok] firewall rule %q is up to date", rule)
			continue
		}
		resp.Infof("[do] firewall rule %q has been added", rule)
	}

	status, err := lyt.OutputCommandRaw("ufw", "status")
	if err != nil {
		return err
	}
	if strings.Contains(status, "Status: active") {
		if err := lyt.RunCommand("ufw", "reload"); err != nil {
			return err
		}
		resp.Info("[ok] firewall is already active (reloaded)")
		return nil
	}

	if err := lyt.RunCommand("ufw", "enable"); err != nil {
		return err
	}

	resp.Info("[do] the firewall has been enabled - active now")

	return nil
}
