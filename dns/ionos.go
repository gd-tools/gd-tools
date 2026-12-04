package dns

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
)

const (
	IonosBaseURL = "https://api.hosting.ionos.com/dns/v1"
)

var (
	ionosToken string
)

func SetIonosToken(token string) {
	ionosToken = token
}

// ionosRecord is the physical record representation used by the IONOS API.
type ionosRecord struct {
	Name     string `json:"name"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Value    string `json:"content"`
	TTL      int    `json:"ttl"`
	Prio     int    `json:"prio"`
	Disabled bool   `json:"disabled"`
}

// ionosZone is the physical zone representation used by the IONOS API.
type ionosZone struct {
	Name    string        `json:"name"`
	ID      string        `json:"id"`
	Type    string        `json:"type"`
	Records []ionosRecord `json:"records"`
}

// ionosExecute implements DNS operations using the IONOS DNS API.
func ionosExecute(ctx context.Context, zone string, rrIn RRSet) error {
	if ionosToken == "" {
		return fmt.Errorf("there is no token for IONOS DNS API")
	}

	api := newAPIClient(IonosBaseURL, func(req *http.Request) {
		req.Header.Set("X-API-Key", ionosToken)
	})

	zone = normalizeZone(zone)
	rr, err := normalizeRRSet(rrIn)
	if err != nil {
		return err
	}

	if err := validateRRSetMode(rr); err != nil {
		return fmt.Errorf("ionos: %w", err)
	}

	theZone, err := ionosGetZone(ctx, api, zone)
	if err != nil {
		return err
	}

	existing := ionosProviderRecords(theZone, rr)

	if rrSetIsSatisfied(rr, existing) {
		count := "1 record"
		if len(rr.Records) != 1 {
			count = fmt.Sprintf("%d records", len(rr.Records))
		}
		ui.Debug("IONOS (%s) no-op %v for %s: %s", theZone.Name, rr.Type, rr.Name, count)

		return nil
	}

	for _, rec := range providerRecordsToDelete(rr, existing) {
		if err := ionosDeleteRecord(ctx, api, theZone, rr, rec); err != nil {
			return err
		}

		msg := fmt.Sprintf("IONOS (%s) deleted %v for %s: %s", theZone.Name, rr.Type, rr.Name, rec.Value)
		ui.Action(msg)
	}

	for _, wanted := range providerRecordsToCreate(rr, existing) {
		if err := ionosCreateRecord(ctx, api, theZone, rr, wanted); err != nil {
			return err
		}

		msg := fmt.Sprintf("IONOS (%s) created %v for %s: %s", theZone.Name, rr.Type, rr.Name, wanted.Value)
		ui.Action(msg)
	}

	return nil
}

func ionosGetZone(ctx context.Context, api *apiClient, name string) (*ionosZone, error) {
	name = normalizeZone(name)

	data, err := api.SendGet(ctx, "/zones")
	if err != nil {
		return nil, fmt.Errorf("ionos: get zone list: %w", err)
	}

	var zones []ionosZone
	if err := json.Unmarshal(data, &zones); err != nil {
		return nil, fmt.Errorf("ionos: decode zone list: %w", err)
	}

	for _, zone := range zones {
		if normalizeZone(zone.Name) != name {
			continue
		}

		return ionosGetZoneByID(ctx, api, zone.ID, name)
	}

	return nil, fmt.Errorf("ionos: zone %q not visible for API token", name)
}

func ionosGetZoneByID(ctx context.Context, api *apiClient, zoneID, name string) (*ionosZone, error) {
	data, err := api.SendGet(ctx, "/zones/"+zoneID)
	if err != nil {
		return nil, fmt.Errorf("ionos: get zone %q: %w", name, err)
	}

	var zone ionosZone
	if err := json.Unmarshal(data, &zone); err != nil {
		return nil, fmt.Errorf("ionos: decode zone %q: %w", name, err)
	}

	return &zone, nil
}

func ionosDeleteRecord(ctx context.Context, api *apiClient, zone *ionosZone, rr RRSet, rec providerRecord) error {
	path := fmt.Sprintf("/zones/%s/records/%s", zone.ID, rec.ID)

	if _, err := api.SendDelete(ctx, path); err != nil {
		return fmt.Errorf("ionos: delete %s record %q for %q in zone %q: %w", rr.Type, rec.Value, rr.Name, zone.Name, err)
	}

	return nil
}

func ionosCreateRecord(ctx context.Context, api *apiClient, zone *ionosZone, rr RRSet, wanted RRecord) error {
	rec := ionosRecord{
		Name:     apexFQDN(zone.Name, rr.Name),
		Type:     strings.ToUpper(string(rr.Type)),
		Value:    wanted.Value,
		TTL:      StandardTTL,
		Prio:     wanted.Prio,
		Disabled: false,
	}

	if _, err := api.SendPost(ctx, "/zones/"+zone.ID+"/records", []ionosRecord{rec}); err != nil {
		return fmt.Errorf("ionos: create %s record %q for %q in zone %q: %w", rr.Type, wanted.Value, rr.Name, zone.Name, err)
	}

	return nil
}

// ionosProviderRecords converts matching IONOS records into the
// canonical common representation used by records.go.
func ionosProviderRecords(zone *ionosZone, rr RRSet) []providerRecord {
	wantType := strings.ToUpper(string(rr.Type))
	wantName := apexFQDN(zone.Name, rr.Name)

	records := make([]providerRecord, 0, len(zone.Records))

	for _, rec := range zone.Records {
		if rec.Disabled {
			continue
		}

		if strings.ToUpper(rec.Type) != wantType {
			continue
		}

		if normalizeZone(rec.Name) != wantName {
			continue
		}

		value := strings.TrimSpace(rec.Value)
		if value == "" {
			continue
		}

		current := providerRecord{
			ID:    rec.ID,
			Value: value,
			Prio:  rec.Prio,
		}

		switch rr.Type {
		case RR_CNAME:
			current.Value = trimDot(value)
			current.Text = current.Value + "."

		case RR_MX:
			current.Value = trimDot(value)
			current.Text = fmt.Sprintf("%d %s.", current.Prio, current.Value)

		case RR_TXT:
			current.Value = ChunkToValue(value)
			current.Text = ValueToChunk(current.Value)

		default:
			current.Text = current.Value
		}

		records = append(records, current)
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].Prio != records[j].Prio {
			return records[i].Prio < records[j].Prio
		}

		return records[i].Value < records[j].Value
	})

	return records
}
