package dns

import (
	"context"
	"fmt"
	"sort"

	"github.com/gd-tools/gd-tools/ui"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var (
	hetznerToken string
)

func SetHetznerToken(token string) {
	hetznerToken = token
}

func hetznerExecute(ctx context.Context, zone string, rrIn RRSet) error {
	if hetznerToken == "" {
		return fmt.Errorf("there is no token for Hetzner hcloud")
	}

	client := hcloud.NewClient(
		hcloud.WithToken(hetznerToken),
	)

	zone = normalizeZone(zone)
	rr, err := normalizeRRSet(rrIn)
	if err != nil {
		return err
	}

	// Load the relevant Hetzner zone.
	theZone, _, err := client.Zone.GetByName(ctx, zone)
	if err != nil {
		return fmt.Errorf("hetzner: get zone %q failed: %w", zone, err)
	}
	if theZone == nil {
		return fmt.Errorf("hetzner: zone %q not visible for token/project", zone)
	}

	hTyp, err := hetznerToType(rr.Type)
	if err != nil {
		return err
	}

	// Convert canonical records into Hetzner RRSet records.
	wanted := make([]hcloud.ZoneRRSetRecord, 0, len(rr.Records))
	for _, v := range rr.Records {
		wanted = append(wanted, hcloud.ZoneRRSetRecord{Value: v.Text})
	}

	// Get existing records.
	currRRSet, _, err := client.Zone.GetRRSetByNameAndType(ctx, theZone, rr.Name, hTyp)
	if err != nil && !hcloud.IsError(err, hcloud.ErrorCodeNotFound) {
		return fmt.Errorf("hetzner: get rrset %s %s %s failed: %w", zone, rr.Name, rr.Type, err)
	}
	missing := currRRSet == nil

	var existing []hcloud.ZoneRRSetRecord
	if currRRSet != nil {
		for _, rec := range currRRSet.Records {
			value := rec.Value
			if rr.Type == RR_TXT {
				value = canonTXTWire(value)
			}
			existing = append(existing, hcloud.ZoneRRSetRecord{Value: value})
		}
		sort.Slice(existing, func(i, j int) bool {
			return existing[i].Value < existing[j].Value
		})
	}

	// Create if missing.
	if missing {
		_, _, err := client.Zone.CreateRRSet(ctx, theZone, hcloud.ZoneRRSetCreateOpts{
			Name:    rr.Name,
			Type:    hTyp,
			TTL:     hcloud.Ptr(StandardTTL),
			Records: wanted,
		})
		if err != nil {
			return fmt.Errorf("hetzner: create rrset %s %s %s failed: %w", zone, rr.Name, rr.Type, err)
		}

		msg := fmt.Sprintf("Hetzner (%s) created %s", zone, rr)
		ui.Action(msg)

		return nil
	}

	// Check if update is necessary.
	if hetznerIsEqual(existing, wanted) {
		ui.Debug("Hetzner (%s) no-op %s", zone, rr)

		return nil
	}

	// Update if different.
	_, _, err = client.Zone.SetRRSetRecords(ctx, currRRSet, hcloud.ZoneRRSetSetRecordsOpts{
		Records: wanted,
	})
	if err != nil {
		return fmt.Errorf("hetzner: update rrset %s %s %s failed: %w", zone, rr.Name, rr.Type, err)
	}

	msg := fmt.Sprintf("Hetzner (%s) updated %s", zone, rr)
	ui.Action(msg)

	return nil
}

func hetznerToType(t RRSetType) (hcloud.ZoneRRSetType, error) {
	switch t {
	case RR_A:
		return hcloud.ZoneRRSetTypeA, nil
	case RR_AAAA:
		return hcloud.ZoneRRSetTypeAAAA, nil
	case RR_CNAME:
		return hcloud.ZoneRRSetTypeCNAME, nil
	case RR_MX:
		return hcloud.ZoneRRSetTypeMX, nil
	case RR_TXT:
		return hcloud.ZoneRRSetTypeTXT, nil
	case RR_CAA:
		return hcloud.ZoneRRSetTypeCAA, nil
	default:
		return "", fmt.Errorf("unsupported RRSetType %q", t)
	}
}

func hetznerIsEqual(a, b []hcloud.ZoneRRSetRecord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i].Value != b[i].Value {
			return false
		}
	}
	return true
}
