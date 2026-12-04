package deploy

import (
	"bytes"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
)

type smtp2goTestTransport func(*http.Request) (*http.Response, error)

func (fn smtp2goTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestSMTP2GOValidatesBothNamesBeforeApplyingEither(t *testing.T) {
	previousTransport, previousUI := http.DefaultTransport, ui.Default
	dns.SetSmtp2goAPIKey("test-key")
	t.Cleanup(func() {
		http.DefaultTransport = previousTransport
		ui.Default = previousUI
		dns.SetSmtp2goAPIKey("")
	})
	for _, tc := range []struct{ name, selector, target, wantError string }{
		{"return-path conflict", "hub", "rp.provider.test", "hub.example.test"},
		{"missing return-path target", "bounce", "", "incomplete return-path CNAME"},
		{"valid records", "bounce", "rp.provider.test", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			http.DefaultTransport = smtp2goTestTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "api.smtp2go.com" {
					t.Fatalf("unexpected provider request: %s", req.URL.Host)
				}
				calls = append(calls, req.URL.Path)
				var data string
				switch req.URL.Path {
				case "/v3/domain/view":
					data = `"fulldomain":"example.test","dkim_selector":"relay-key","dkim_expected":"dkim.provider.test","rpath_selector":"` +
						tc.selector + `","rpath_expected":"` + tc.target + `"`
				case "/v3/domain/verify":
					data = `"fulldomain":"example.test","dkim_verified":true,"rpath_verified":true`
				default:
					t.Fatalf("unexpected SMTP2GO request: %s", req.URL.Path)
				}
				body := `{"data":{"domains":[{"domain":{` + data + `}}]}}`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			org := &resource.Organization{Origin: "example.test", MailHost: "hub", WebmailHost: "inbox",
				Servers: []resource.Server{{HostName: "hub", DomainName: "example.test", IPv4Addr: "192.0.2.1", IPv6Addr: "2001:db8::1"}},
			}
			srv := &org.Servers[0]
			org.Domains = []resource.Domain{{Organization: org, Server: srv, DomName: org.Origin, Smtp2go: true}}
			var output bytes.Buffer
			ui.Default = ui.New(&output, io.Discard)
			err := dnsMailServer(t.Context(), &DeployContext{Organization: org, Server: srv, SkipDNS: true})
			wantCalls := []string{"/v3/domain/view"}
			dkim := strings.Contains(output.String(), "CNAME for relay-key._domainkey:")
			returnPath := strings.Contains(output.String(), "CNAME for "+tc.selector+":")
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || dkim || returnPath {
					t.Fatalf("invalid SMTP2GO pair was not rejected before DNS: %v", err)
				}
			} else {
				wantCalls = append(wantCalls, "/v3/domain/verify")
				if err != nil || !dkim || !returnPath {
					t.Fatalf("valid SMTP2GO pair was not applied: %v", err)
				}
			}
			if !slices.Equal(calls, wantCalls) {
				t.Fatalf("SMTP2GO calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}
