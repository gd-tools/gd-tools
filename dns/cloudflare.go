package dns

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/ui"
)

const (
	CloudflareBaseURL = "https://api.cloudflare.com/client/v4"
)

var (
	cloudflareToken string
)

func SetCloudflareToken(token string) {
	cloudflareToken = token
}

// cloudflareRecord is the physical record representation used by the Cloudflare API.
type cloudflareRecord struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Value     string `json:"content"`
	TTL       int    `json:"ttl"`
	Prio      int    `json:"priority"`
	Proxied   bool   `json:"proxied"`
	Proxiable bool   `json:"proxiable"`
}

// cloudflareZone is the physical zone representation used by the Cloudflare API.
type cloudflareZone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// cloudflareRecordCreate describes a record sent to the Cloudflare API.
type cloudflareRecordCreate struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Value   string `json:"content"`
	TTL     int    `json:"ttl"`
	Prio    int    `json:"priority,omitempty"`
	Proxied *bool  `json:"proxied,omitempty"`
}

type cloudflareMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cloudflareResponse[T any] struct {
	Success  bool                `json:"success"`
	Errors   []cloudflareMessage `json:"errors"`
	Messages []cloudflareMessage `json:"messages"`
	Result   T                   `json:"result"`
}

// cloudflareExecute implements DNS operations using the Cloudflare DNS API.
func cloudflareExecute(ctx context.Context, zone string, rrIn RRSet) error {
	if cloudflareToken == "" {
		return fmt.Errorf("there is no token for Cloudflare DNS API")
	}

	api := newAPIClient(CloudflareBaseURL, func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+cloudflareToken)
	})

	zone = normalizeZone(zone)
	rr, err := normalizeRRSet(rrIn)
	if err != nil {
		return err
	}

	if err := validateRRSetMode(rr); err != nil {
		return fmt.Errorf("cloudflare: %w", err)
	}

	theZone, err := cloudflareGetZone(ctx, api, zone)
	if err != nil {
		return err
	}

	existing, err := cloudflareGetRecords(ctx, api, theZone, rr)
	if err != nil {
		return err
	}

	if rrSetIsSatisfied(rr, existing) {
		count := "1 record"
		if len(rr.Records) != 1 {
			count = fmt.Sprintf("%d records", len(rr.Records))
		}

		ui.Debug("Cloudflare (%s) no-op %v for %s: %s", theZone.Name, rr.Type, rr.Name, count)
		return nil
	}

	for _, rec := range providerRecordsToDelete(rr, existing) {
		if err := cloudflareDeleteRecord(ctx, api, theZone, rr, rec); err != nil {
			return err
		}

		msg := fmt.Sprintf("Cloudflare (%s) deleted %v for %s: %s", theZone.Name, rr.Type, rr.Name, rec.Value)
		ui.Action(msg)
	}

	for _, wanted := range providerRecordsToCreate(rr, existing) {
		if err := cloudflareCreateRecord(ctx, api, theZone, rr, wanted); err != nil {
			return err
		}

		msg := fmt.Sprintf("Cloudflare (%s) created %v for %s: %s", theZone.Name, rr.Type, rr.Name, wanted.Value)
		ui.Action(msg)
	}

	return nil
}

func cloudflareGetZone(ctx context.Context, api *apiClient, name string) (*cloudflareZone, error) {
	name = normalizeZone(name)

	query := url.Values{}
	query.Set("name", name)
	query.Set("per_page", "50")

	data, err := api.SendGet(ctx, "/zones?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("cloudflare: get zone %q: %w", name, err)
	}

	response, err := decodeCloudflareResponse[[]cloudflareZone](data)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: get zone %q: %w", name, err)
	}

	for _, zone := range response.Result {
		if normalizeZone(zone.Name) == name {
			return &zone, nil
		}
	}

	return nil, fmt.Errorf("cloudflare: zone %q not visible for API token", name)
}

func cloudflareGetRecords(ctx context.Context, api *apiClient, zone *cloudflareZone, rr RRSet) ([]providerRecord, error) {
	query := url.Values{}
	query.Set("name", apexFQDN(zone.Name, rr.Name))
	query.Set("type", strings.ToUpper(string(rr.Type)))
	query.Set("per_page", "100")

	path := fmt.Sprintf("/zones/%s/dns_records?%s", zone.ID, query.Encode())

	data, err := api.SendGet(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: get %s records for %q in zone %q: %w", rr.Type, rr.Name, zone.Name, err)
	}

	response, err := decodeCloudflareResponse[[]cloudflareRecord](data)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: get %s records for %q in zone %q: %w", rr.Type, rr.Name, zone.Name, err)
	}

	wantType := strings.ToUpper(string(rr.Type))
	wantName := apexFQDN(zone.Name, rr.Name)

	records := make([]providerRecord, 0, len(response.Result))

	for _, rec := range response.Result {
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

	return records, nil
}

func cloudflareDeleteRecord(ctx context.Context, api *apiClient, zone *cloudflareZone, rr RRSet, rec providerRecord) error {
	path := fmt.Sprintf("/zones/%s/dns_records/%s", zone.ID, rec.ID)

	data, err := api.SendDelete(ctx, path)
	if err != nil {
		return fmt.Errorf("cloudflare: delete %s record %q for %q in zone %q: %w", rr.Type, rec.Value, rr.Name, zone.Name, err)
	}

	if _, err := decodeCloudflareResponse[struct {
		ID string `json:"id"`
	}](data); err != nil {
		return fmt.Errorf("cloudflare: delete %s record %q for %q in zone %q: %w", rr.Type, rec.Value, rr.Name, zone.Name, err)
	}

	return nil
}

func cloudflareCreateRecord(ctx context.Context, api *apiClient, zone *cloudflareZone, rr RRSet, wanted RRecord) error {
	rec := cloudflareRecordCreate{
		Name:  apexFQDN(zone.Name, rr.Name),
		Type:  strings.ToUpper(string(rr.Type)),
		Value: wanted.Value,
		TTL:   StandardTTL,
		Prio:  wanted.Prio,
	}

	switch rr.Type {
	case RR_A, RR_AAAA, RR_CNAME:
		proxied := false
		rec.Proxied = &proxied
	}

	data, err := api.SendPost(ctx, "/zones/"+zone.ID+"/dns_records", rec)
	if err != nil {
		return fmt.Errorf("cloudflare: create %s record %q for %q in zone %q: %w", rr.Type, wanted.Value, rr.Name, zone.Name, err)
	}

	if _, err := decodeCloudflareResponse[cloudflareRecord](data); err != nil {
		return fmt.Errorf("cloudflare: create %s record %q for %q in zone %q: %w", rr.Type, wanted.Value, rr.Name, zone.Name, err)
	}

	return nil
}

func decodeCloudflareResponse[T any](data []byte) (*cloudflareResponse[T], error) {
	var response cloudflareResponse[T]

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode API response: %w", err)
	}

	if response.Success {
		return &response, nil
	}

	if len(response.Errors) == 0 {
		return nil, fmt.Errorf("API request failed")
	}

	messages := make([]string, 0, len(response.Errors))
	for _, apiErr := range response.Errors {
		if apiErr.Code != 0 {
			messages = append(messages, fmt.Sprintf("%d: %s", apiErr.Code, apiErr.Message))
			continue
		}

		messages = append(messages, apiErr.Message)
	}

	return nil, fmt.Errorf("API request failed: %s", strings.Join(messages, "; "))
}
