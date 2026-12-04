package resource

import (
	"strings"
	"testing"
)

func TestValidateArgsFQDN(t *testing.T) {
	host, domain, err := ValidateArgsFQDN([]string{" Cloud.Apps. ", " Example.TEST. "})
	if err != nil || host != "cloud.apps" || domain != "example.test" {
		t.Fatalf("FQDN = %q.%q, %v", host, domain, err)
	}
	for _, tc := range []struct{ host, domain, want string }{
		{"", "example.test", "empty"},
		{"invalid host", "example.test", "invalid label"},
		{"mail", "localhost", "at least one dot"},
		{"mail", strings.Repeat("x", 64) + ".test", "oversized label"},
	} {
		if _, _, err := ValidateArgsFQDN([]string{tc.host, tc.domain}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("validation = %v, want %q", err, tc.want)
		}
	}
}
