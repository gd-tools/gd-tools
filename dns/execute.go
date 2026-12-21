package dns

import (
	"context"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
)

// ExecuteDNS applies a record set through the selected provider.
// An empty provider leaves DNS under manual management.
func ExecuteDNS(ctx context.Context, provider, zone string, rr RRSet) error {
	if rr.Mode == "" {
		panic("missing Mode in Execute(DNS)")
	}
	if rr.Mode == RRSetPrefix && strings.TrimSpace(rr.Prefix) == "" {
		panic("missing Prefix in ExecuteDNS()")
	}

	switch provider {
	case "cloudflare":
		return cloudflareExecute(ctx, zone, rr)
	case "hetzner":
		return hetznerExecute(ctx, zone, rr)
	case "ionos":
		return ionosExecute(ctx, zone, rr)
	case "":
		ui.Action(fmt.Sprintf("NoProvider (%s) %s for %s: %v", zone, rr.Type, rr.Name, rr.Records))
		return nil
	default:
		return fmt.Errorf("unsupported DNS provider %q for zone %q", provider, zone)
	}
}

func apexFQDN(zone, name string) string {
	zone = normalizeZone(zone)
	name = normalizeName(name)

	if name == "@" {
		return zone
	}

	return name + "." + zone
}
