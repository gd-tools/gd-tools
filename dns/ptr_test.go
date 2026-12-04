package dns

import (
	"errors"
	"strings"
	"testing"
)

func TestVerifyPTR(t *testing.T) {
	original := netLookupAddr
	t.Cleanup(func() { netLookupAddr = original })
	lookupErr := errors.New("resolver unavailable")
	for _, tc := range []struct {
		name  string
		names []string
		err   error
	}{
		{name: "matches one of the PTR targets", names: []string{"other.example.test", "MAIL.Example.Test."}},
		{name: "mismatch", names: []string{"other.example.test"}},
		{name: "lookup error", err: lookupErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			netLookupAddr = func(ip string) ([]string, error) {
				if ip != "192.0.2.10" {
					t.Errorf("lookup address = %q", ip)
				}
				return tc.names, tc.err
			}
			err := VerifyPTR("192.0.2.10", "mail.example.test")
			switch tc.name {
			case "mismatch":
				if err == nil || !strings.Contains(err.Error(), "PTR mismatch") {
					t.Errorf("expected PTR mismatch, got %v", err)
				}
			default:
				if !errors.Is(err, tc.err) {
					t.Errorf("VerifyPTR = %v, want %v", err, tc.err)
				}
			}
		})
	}
}
