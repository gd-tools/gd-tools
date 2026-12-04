package dns

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type dnsRoundTripper func(*http.Request) (*http.Response, error)

func (fn dnsRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestCloudflareSPFReconciliation(t *testing.T) {
	oldTransport, oldToken := http.DefaultTransport, cloudflareToken
	t.Cleanup(func() {
		http.DefaultTransport = oldTransport
		SetCloudflareToken(oldToken)
	})
	SetCloudflareToken("synthetic-token")
	var calls []string
	current := "v=spf1 -all"
	http.DefaultTransport = dnsRoundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "Bearer synthetic-token" {
			t.Fatal("missing Cloudflare authorization")
		}
		path := strings.TrimPrefix(req.URL.Path, "/client/v4")
		call := req.Method + " " + path
		calls = append(calls, call)
		var result string
		switch call {
		case "GET /zones":
			if req.URL.Query().Get("name") != "example.test" {
				t.Errorf("unexpected zone query: %s", req.URL.RawQuery)
			}
			result = `[{"id":"zone","name":"example.test"}]`
		case "GET /zones/zone/dns_records":
			if query := req.URL.Query(); query.Get("type") != "TXT" || query.Get("name") != "example.test" {
				t.Errorf("unexpected record filter: %s", req.URL.RawQuery)
			}
			result = `[{"id":"spf","type":"TXT","name":"example.test","content":"` + current + `"},
				{"id":"verification","type":"TXT","name":"example.test","content":"verification=abc"}]`
		case "DELETE /zones/zone/dns_records/spf":
			result = `{"id":"spf"}`
		case "POST /zones/zone/dns_records":
			var record cloudflareRecordCreate
			if err := json.NewDecoder(req.Body).Decode(&record); err != nil {
				t.Fatal(err)
			}
			if record.Name != "example.test" || record.Type != "TXT" || record.Value != "v=spf1 ~all" || record.TTL != StandardTTL {
				t.Errorf("unexpected SPF payload: %+v", record)
			}
			current = record.Value
			result = `{"id":"spf"}`
		default:
			t.Fatalf("unexpected Cloudflare request: %s", call)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"success":true,"result":` + result + `}`))}, nil
	})

	for range 2 {
		if err := SetSPF(t.Context(), OptionsDNS{Provider: "cloudflare"}, "EXAMPLE.TEST.", "@", "v=spf1 ~all"); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"GET /zones", "GET /zones/zone/dns_records", "DELETE /zones/zone/dns_records/spf", "POST /zones/zone/dns_records",
		"GET /zones", "GET /zones/zone/dns_records",
	}
	if !slices.Equal(calls, want) {
		t.Errorf("Cloudflare calls = %q, want %q", calls, want)
	}
}
