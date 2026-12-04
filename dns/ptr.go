package dns

import (
	"fmt"
	"net"
	"strings"
)

var netLookupAddr = net.LookupAddr

// VerifyPTR verifies that the reverse DNS entry for ip points to fqdn.
func VerifyPTR(ip, fqdn string) error {
	names, err := netLookupAddr(ip)
	if err != nil {
		return fmt.Errorf("reverse lookup for %s failed: %w", ip, err)
	}

	expected := strings.TrimSuffix(strings.ToLower(fqdn), ".")

	for _, name := range names {
		name = strings.TrimSuffix(strings.ToLower(name), ".")
		if name == expected {
			return nil
		}
	}

	return fmt.Errorf("PTR mismatch for %s: got %v, expected %s",
		ip, names, fqdn)
}
