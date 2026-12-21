package dns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	smtp2goAPIBase = "https://api.smtp2go.com/v3"
)

var (
	smtp2goAPIKey string
)

// SetSmtp2goAPIKey sets the SMTP2GO API key for the current organization.
func SetSmtp2goAPIKey(apiKey string) {
	smtp2goAPIKey = apiKey
}

type smtp2goResponse struct {
	RequestID string      `json:"request_id"`
	Data      smtp2goData `json:"data"`
}

type smtp2goData struct {
	Domains   []smtp2goDomainInfo `json:"domains"`
	Error     string              `json:"error"`
	ErrorCode string              `json:"error_code"`
}

type smtp2goDomainInfo struct {
	Domain smtp2goDomain `json:"domain"`
}

type smtp2goDomain struct {
	FullDomain string `json:"fulldomain"`

	DKIMExpected string `json:"dkim_expected"`
	DKIMSelector string `json:"dkim_selector"`
	DKIMVerified bool   `json:"dkim_verified"`
	DKIMStatus   string `json:"dkim_status"`

	RPathExpected string `json:"rpath_expected"`
	RPathSelector string `json:"rpath_selector"`
	RPathVerified bool   `json:"rpath_verified"`
	RPathStatus   string `json:"rpath_status"`
}

// smtp2goRequest performs a request against the SMTP2GO API.
func smtp2goRequest(
	ctx context.Context,
	endpoint string,
	body any,
) (*smtp2goResponse, error) {
	if smtp2goAPIKey == "" {
		return nil, fmt.Errorf("SMTP2GO API key is not configured")
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode SMTP2GO request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		smtp2goAPIBase+endpoint,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf("create SMTP2GO request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Smtp2go-Api-Key", smtp2goAPIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"SMTP2GO %s request failed: %w",
			endpoint,
			err,
		)
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf(
			"read SMTP2GO %s response: %w",
			endpoint,
			err,
		)
	}

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf(
			"SMTP2GO %s returned %s: %s",
			endpoint,
			resp.Status,
			string(respData),
		)
	}

	var result smtp2goResponse
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf(
			"decode SMTP2GO %s response: %w",
			endpoint,
			err,
		)
	}

	if result.Data.Error != "" {
		return nil, fmt.Errorf(
			"SMTP2GO %s: %s (%s)",
			endpoint,
			result.Data.Error,
			result.Data.ErrorCode,
		)
	}

	return &result, nil
}

// smtp2goViewDomains returns all sender domains registered in the account.
func smtp2goViewDomains(
	ctx context.Context,
) ([]smtp2goDomainInfo, error) {
	resp, err := smtp2goRequest(
		ctx,
		"/domain/view",
		struct{}{},
	)
	if err != nil {
		return nil, err
	}

	return resp.Data.Domains, nil
}

// smtp2goAddDomain adds a sender domain to the SMTP2GO account.
func smtp2goAddDomain(
	ctx context.Context,
	domain string,
) (*smtp2goDomainInfo, error) {
	resp, err := smtp2goRequest(
		ctx,
		"/domain/add",
		struct {
			Domain string `json:"domain"`
		}{
			Domain: domain,
		},
	)
	if err != nil {
		return nil, err
	}

	if len(resp.Data.Domains) != 1 {
		return nil, fmt.Errorf(
			"SMTP2GO domain/add returned %d domains for %s",
			len(resp.Data.Domains),
			domain,
		)
	}

	return &resp.Data.Domains[0], nil
}

// smtp2goVerifyDomain verifies the DKIM and return-path DNS records
// of a sender domain.
func smtp2goVerifyDomain(
	ctx context.Context,
	domain string,
) (*smtp2goDomainInfo, error) {
	resp, err := smtp2goRequest(
		ctx,
		"/domain/verify",
		struct {
			Domain         string `json:"domain"`
			RequisitionSSL bool   `json:"requisition_ssl"`
		}{
			Domain:         domain,
			RequisitionSSL: false,
		},
	)
	if err != nil {
		return nil, err
	}

	if len(resp.Data.Domains) != 1 {
		return nil, fmt.Errorf(
			"SMTP2GO domain/verify returned %d domains for %s",
			len(resp.Data.Domains),
			domain,
		)
	}

	return &resp.Data.Domains[0], nil
}

// smtp2goFindDomain finds a sender domain in a domain list.
func smtp2goFindDomain(
	domains []smtp2goDomainInfo,
	domain string,
) *smtp2goDomainInfo {
	for i := range domains {
		if domains[i].Domain.FullDomain == domain {
			return &domains[i]
		}
	}

	return nil
}

// smtp2goEnsureDomain returns the existing SMTP2GO sender domain or
// creates it if it does not exist yet.
func smtp2goEnsureDomain(
	ctx context.Context,
	domain string,
) (*smtp2goDomainInfo, error) {
	domains, err := smtp2goViewDomains(ctx)
	if err != nil {
		return nil, err
	}

	if info := smtp2goFindDomain(domains, domain); info != nil {
		return info, nil
	}

	return smtp2goAddDomain(ctx, domain)
}

// Smtp2goCNAMEs holds the DNS names returned for one sender domain.
type Smtp2goCNAMEs struct {
	Domain         string
	DKIMName       string
	ReturnPathName string
	dkimTarget     string
	returnTarget   string
	Provider       string
}

// FQDNs returns the record owners in the same form used by the DNS providers.
func (records Smtp2goCNAMEs) FQDNs() (dkim, returnPath string) {
	return apexFQDN(records.Domain, records.DKIMName), apexFQDN(records.Domain, records.ReturnPathName)
}

// PrepareSmtp2go obtains both CNAMEs before any DNS record is written.
func PrepareSmtp2go(ctx context.Context, provider, domain string) (Smtp2goCNAMEs, error) {
	info, err := smtp2goEnsureDomain(ctx, domain)
	if err != nil {
		return Smtp2goCNAMEs{}, err
	}
	d := info.Domain
	dkim := strings.TrimSpace(d.DKIMSelector)
	returnPath := strings.TrimSpace(d.RPathSelector)
	dkimTarget := strings.TrimSpace(d.DKIMExpected)
	returnTarget := strings.TrimSpace(d.RPathExpected)
	if dkim == "" || dkimTarget == "" {
		return Smtp2goCNAMEs{}, fmt.Errorf("SMTP2GO returned an incomplete DKIM CNAME for %q", domain)
	}
	if returnPath == "" || returnTarget == "" {
		return Smtp2goCNAMEs{}, fmt.Errorf("SMTP2GO returned an incomplete return-path CNAME for %q", domain)
	}
	return Smtp2goCNAMEs{
		Domain: domain, DKIMName: dkim + "._domainkey", ReturnPathName: returnPath,
		dkimTarget: dkimTarget, returnTarget: returnTarget, Provider: provider,
	}, nil
}

// Apply writes the validated CNAMEs and verifies them with SMTP2GO.
func (records Smtp2goCNAMEs) Apply(ctx context.Context) error {
	domain := records.Domain
	if err := SetCNAME(ctx, records.Provider, domain, records.DKIMName, records.dkimTarget); err != nil {
		return err
	}
	if err := SetCNAME(ctx, records.Provider, domain, records.ReturnPathName, records.returnTarget); err != nil {
		return err
	}

	info, err := smtp2goVerifyDomain(ctx, domain)
	if err != nil {
		return err
	}
	d := info.Domain

	if !d.DKIMVerified {
		return fmt.Errorf(
			"SMTP2GO DKIM verification pending for %s: %s",
			domain,
			d.DKIMStatus,
		)
	}

	if !d.RPathVerified {
		return fmt.Errorf(
			"SMTP2GO return-path verification pending for %s: %s",
			domain,
			d.RPathStatus,
		)
	}

	return nil
}
