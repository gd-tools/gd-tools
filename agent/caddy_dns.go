package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

var (
	checkCaddyDNS  = dns.CheckPublic
	readCaddyHosts = activeCaddyHosts
)

func checkNewCaddySites(ctx context.Context, lyt *layout.Layout, files []protocol.File, resp *protocol.Response) error {
	var expected []protocol.PublicDNS
	for _, file := range files {
		expected = append(expected, file.PublicDNS...)
	}
	if len(expected) == 0 {
		return nil
	}

	// Network checks run before publication and outside the Caddy mutex.
	probeCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	active, err := readCaddyHosts(probeCtx, lyt)
	if err != nil {
		return err
	}
	var pending []protocol.PublicDNS
	seen := make(map[string]protocol.PublicDNS)
	for _, record := range expected {
		name := normalizeCaddyHost(record.Name)
		if previous, ok := seen[name]; ok {
			if previous != record {
				return fmt.Errorf("conflicting public DNS expectations for %s", name)
			}
			continue
		}
		seen[name] = record
		if !active[name] {
			pending = append(pending, record)
		}
	}
	if len(pending) > 0 {
		if err := checkCaddyDNS(probeCtx, pending); err != nil {
			resp.DNSPending = err.Error()
		}
	}
	return ctx.Err()
}

type caddyHostRoute struct {
	Match []struct {
		Host []string `json:"host"`
	} `json:"match"`
	Handle []struct {
		Routes []caddyHostRoute `json:"routes"`
	} `json:"handle"`
}

func collectCaddyHosts(routes []caddyHostRoute, hosts map[string]bool) {
	for _, route := range routes {
		for _, matcher := range route.Match {
			for _, host := range matcher.Host {
				hosts[normalizeCaddyHost(host)] = true
			}
		}
		for _, handler := range route.Handle {
			collectCaddyHosts(handler.Routes, hosts)
		}
	}
}

func normalizeCaddyHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

func activeCaddyHosts(ctx context.Context, lyt *layout.Layout) (map[string]bool, error) {
	out, err := lyt.OutputCommandRawDirContext(ctx, "/", nil, "systemctl", "show", "--property=ActiveState", "--value", "caddy")
	if err != nil {
		return nil, fmt.Errorf("read Caddy service state for DNS readiness: %w", err)
	}
	switch state := strings.TrimSpace(out); state {
	case "inactive", "failed":
		return nil, nil
	case "active":
	default:
		return nil, fmt.Errorf("Caddy service state is %q", state)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:2019/config/apps/", nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("read active Caddy configuration: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("read active Caddy configuration: HTTP %d", response.StatusCode)
	}
	return decodeActiveCaddyHosts(io.LimitReader(response.Body, 4<<20))
}

func decodeActiveCaddyHosts(input io.Reader) (map[string]bool, error) {
	var apps struct {
		HTTP struct {
			Servers map[string]struct {
				Routes []caddyHostRoute `json:"routes"`
			} `json:"servers"`
		} `json:"http"`
		TLS struct {
			Certificates struct {
				Automate []string `json:"automate"`
			} `json:"certificates"`
		} `json:"tls"`
	}
	if err := json.NewDecoder(input).Decode(&apps); err != nil {
		return nil, fmt.Errorf("decode active Caddy configuration: %w", err)
	}
	hosts := make(map[string]bool)
	for _, server := range apps.HTTP.Servers {
		collectCaddyHosts(server.Routes, hosts)
	}
	for _, host := range apps.TLS.Certificates.Automate {
		hosts[normalizeCaddyHost(host)] = true
	}
	return hosts, nil
}
