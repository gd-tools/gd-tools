package dns

import (
	"context"
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
)

type OptionsDNS struct {
	Provider string
	SkipDNS  bool
	SkipMX   bool
}

// ExecuteDNS applies a record set through the selected provider after honoring the skip flags.
// An empty provider leaves DNS under manual management.
func ExecuteDNS(ctx context.Context, opts OptionsDNS, zone string, rr RRSet) error {
	if rr.Mode == "" {
		panic("missing Mode in Execute(DNS)")
	}
	if rr.Mode == RRSetPrefix && strings.TrimSpace(rr.Prefix) == "" {
		panic("missing Prefix in ExecuteDNS()")
	}

	if opts.SkipDNS {
		ui.Action(fmt.Sprintf("SkipDNS (%s) %s for %s: %v", zone, rr.Type, rr.Name, rr.Records))
		return nil
	}

	if opts.SkipMX {
		if rr.Type == RR_MX || rr.Prefix == "v=spf1" || (rr.Type == RR_CNAME && rr.Name == "mta-sts") {
			ui.Action(fmt.Sprintf("SkipMX (%s) %s for %s: %v", zone, rr.Type, rr.Name, rr.Records))
			return nil
		}
	}

	switch opts.Provider {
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
		return fmt.Errorf("unsupported DNS provider %q for zone %q", opts.Provider, zone)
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
