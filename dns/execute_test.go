package dns

import (
	"strings"
	"testing"
)

func TestExecuteDNSDispatchAndSkip(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts OptionsDNS
		rr   RRSet
		want string
	}{
		{"no provider", OptionsDNS{}, RRSet{Type: RR_A, Mode: RRSetReplace}, ""},
		{"unknown provider", OptionsDNS{Provider: "cloudfare"}, RRSet{Type: RR_A, Mode: RRSetReplace}, `unsupported DNS provider "cloudfare" for zone "example.test"`},
		{"skip all with unknown provider", OptionsDNS{Provider: "cloudfare", SkipDNS: true}, RRSet{Type: RR_A, Mode: RRSetReplace}, ""},
		{"skip all", OptionsDNS{Provider: "cloudflare", SkipDNS: true}, RRSet{Type: RR_A, Mode: RRSetReplace}, ""},
		{"skip MX", OptionsDNS{Provider: "cloudflare", SkipMX: true}, RRSet{Type: RR_MX, Mode: RRSetReplace}, ""},
		{"skip SPF", OptionsDNS{Provider: "cloudflare", SkipMX: true}, RRSet{Type: RR_TXT, Mode: RRSetPrefix, Prefix: "v=spf1"}, ""},
		{"skip MTA-STS alias", OptionsDNS{Provider: "cloudflare", SkipMX: true}, RRSet{Type: RR_CNAME, Name: "mta-sts", Mode: RRSetReplace}, ""},
		{"address still dispatched", OptionsDNS{Provider: "cloudflare", SkipMX: true}, RRSet{Type: RR_A, Mode: RRSetReplace}, "Cloudflare"},
		{"hetzner", OptionsDNS{Provider: "hetzner"}, RRSet{Type: RR_A, Mode: RRSetReplace}, "Hetzner"},
		{"ionos", OptionsDNS{Provider: "ionos"}, RRSet{Type: RR_A, Mode: RRSetReplace}, "IONOS"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ExecuteDNS(t.Context(), tc.opts, "example.test", tc.rr)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ExecuteDNS error = %v, want %q", err, tc.want)
			}
		})
	}
}
