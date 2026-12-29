package smtp2go

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	apiBase = "https://eu2-api.smtp2go.com/v3"
	timeout = 30 * time.Second
)

type Client struct {
	APIKey string
}

type Domain struct {
	FullDomain    string `json:"fulldomain"`
	DKIMExpected  string `json:"dkim_expected"`
	DKIMSelector  string `json:"dkim_selector"`
	DKIMVerified  bool   `json:"dkim_verified"`
	DKIMStatus    string `json:"dkim_status"`
	RPathExpected string `json:"rpath_expected"`
	RPathSelector string `json:"rpath_selector"`
	RPathVerified bool   `json:"rpath_verified"`
	RPathStatus   string `json:"rpath_status"`
}

// Verified reports whether both required DNS records have been verified.
func (d Domain) Verified() bool {
	return d.DKIMVerified && d.RPathVerified
}

type response struct {
	RequestID string `json:"request_id"`
	Data      struct {
		Domains []struct {
			Domain Domain `json:"domain"`
		} `json:"domains"`
		Error     string `json:"error"`
		ErrorCode string `json:"error_code"`
	} `json:"data"`
}

func (c Client) request(ctx context.Context, endpoint string, body any) (*response, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("SMTP2GO API key is not configured")
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode SMTP2GO request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, apiBase+endpoint, bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf("create SMTP2GO request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Smtp2go-Api-Key", c.APIKey)

	client := http.Client{Timeout: timeout}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SMTP2GO %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read SMTP2GO response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"SMTP2GO %s returned %s: %s",
			endpoint, resp.Status, data,
		)
	}

	var result response
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode SMTP2GO response: %w", err)
	}

	if result.Data.Error != "" {
		return nil, fmt.Errorf(
			"SMTP2GO %s: %s (%s)",
			endpoint, result.Data.Error, result.Data.ErrorCode,
		)
	}

	return &result, nil
}

// ViewDomains returns all registered sender domains.
func (c Client) ViewDomains(ctx context.Context) ([]Domain, error) {
	resp, err := c.request(ctx, "/domain/view", struct{}{})
	if err != nil {
		return nil, err
	}

	domains := make([]Domain, 0, len(resp.Data.Domains))
	for _, entry := range resp.Data.Domains {
		domains = append(domains, entry.Domain)
	}

	return domains, nil
}

// AddDomain registers a sender domain without automatic verification.
func (c Client) AddDomain(ctx context.Context, domain string) (*Domain, error) {
	resp, err := c.request(ctx, "/domain/add", struct {
		Domain         string `json:"domain"`
		AutoVerify     bool   `json:"auto_verify"`
		RequisitionSSL bool   `json:"requisition_ssl"`
	}{
		Domain:         domain,
		AutoVerify:     false,
		RequisitionSSL: false,
	})
	if err != nil {
		return nil, err
	}

	if len(resp.Data.Domains) != 1 {
		return nil, fmt.Errorf(
			"SMTP2GO domain/add returned %d domains for %q",
			len(resp.Data.Domains), domain,
		)
	}

	return &resp.Data.Domains[0].Domain, nil
}

// VerifyDomain requests DNS verification for a sender domain.
// An unverified domain is a valid response, not an error.
func (c Client) VerifyDomain(ctx context.Context, domain string) (*Domain, error) {
	resp, err := c.request(ctx, "/domain/verify", struct {
		Domain         string `json:"domain"`
		RequisitionSSL bool   `json:"requisition_ssl"`
	}{
		Domain:         domain,
		RequisitionSSL: false,
	})
	if err != nil {
		return nil, err
	}

	if len(resp.Data.Domains) != 1 {
		return nil, fmt.Errorf(
			"SMTP2GO domain/verify returned %d domains for %q",
			len(resp.Data.Domains), domain,
		)
	}

	return &resp.Data.Domains[0].Domain, nil
}
