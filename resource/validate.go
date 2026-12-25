package resource

import (
	"fmt"
	"net"
	"regexp"
	"strings"

	"golang.org/x/net/publicsuffix"
)

var (
	dnsLabelRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
)

// ValidateNotEmpty rejects empty and whitespace-only strings.
func ValidateNotEmpty(name string, valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateNotEmpty()")
	}

	if strings.TrimSpace(*valuePtr) == "" {
		return fmt.Errorf("%s must not be empty", name)
	}

	return nil
}

// ValidatePort checks the TCP port range.
func ValidatePort(name string, port *int) error {
	if *port < 1 || *port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535, got %d", name, *port)
	}
	return nil
}

// normalizeDNSName returns a canonical DNS name for comparisons and storage.
func normalizeDNSName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.TrimRight(name, ".")

	return name
}

// validateDNSName validates a normalized DNS name.
func validateDNSName(name, kind string, requireDot bool) error {
	if name == "" {
		return fmt.Errorf("%s must not be empty", kind)
	}

	if len(name) > 253 {
		return fmt.Errorf("%s %q is too long", kind, name)
	}

	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return fmt.Errorf("%s %q must not start or end with a dot", kind, name)
	}

	if strings.Contains(name, "..") {
		return fmt.Errorf("%s %q must not contain empty labels", kind, name)
	}

	if requireDot && !strings.Contains(name, ".") {
		return fmt.Errorf("%s %q must contain at least one dot", kind, name)
	}

	labels := strings.Split(name, ".")
	for _, label := range labels {
		if len(label) > 63 {
			return fmt.Errorf(
				"%s %q contains an oversized label %q",
				kind,
				name,
				label,
			)
		}

		if !dnsLabelRE.MatchString(label) {
			return fmt.Errorf(
				"%s %q contains invalid label %q",
				kind,
				name,
				label,
			)
		}
	}

	return nil
}

// ValidateHostName validates and normalizes the host portion of a DNS name.
//
// The host portion may contain multiple labels, for example "cloud.apps".
// Unlike a domain name, it does not have to contain a dot.
func ValidateHostName(valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateHostName()")
	}

	name := normalizeDNSName(*valuePtr)

	if err := validateDNSName(name, "host", false); err != nil {
		return err
	}

	*valuePtr = name

	return nil
}

// ValidateDomainName validates and normalizes a DNS domain name.
//
// A domain name must contain at least one dot.
func ValidateDomainName(valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateDomainName()")
	}

	name := normalizeDNSName(*valuePtr)

	if err := validateDNSName(name, "domain", true); err != nil {
		return err
	}

	*valuePtr = name

	return nil
}

// ValidateArgsFQDN validates the host and domain from (Cobra) args.
func ValidateArgsFQDN(args []string) (string, string, error) {
	if len(args) != 2 {
		panic("bad number of args in ValidateArgsFQDN()")
	}

	host := args[0]
	if err := ValidateHostName(&host); err != nil {
		return "", "", err
	}

	domain := args[1]
	if err := ValidateDomainName(&domain); err != nil {
		return "", "", err
	}

	return host, domain, nil
}

// ValidateServer validates an existing server in the organization.
func ValidateServer(_ string, valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateServer()")
	}

	org, _ := GetOrganization(false)
	if _, _, err := org.FindServer(*valuePtr); err != nil {
		return err
	}

	return nil
}

// ValidateSenderDomain excludes IP literals and public suffixes from reputation lists.
func ValidateSenderDomain(name *string) error {
	if err := ValidateDomainName(name); err != nil {
		return err
	}
	if _, err := publicsuffix.EffectiveTLDPlusOne(*name); err != nil || net.ParseIP(*name) != nil {
		return fmt.Errorf("invalid sender domain %q", *name)
	}
	return nil
}

// ValidateIPv4 validates and normalizes an IPv4 address.
func ValidateIPv4(valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateIPv4()")
	}

	value := strings.TrimSpace(*valuePtr)

	ip := net.ParseIP(value)
	if ip == nil || ip.To4() == nil {
		return fmt.Errorf("invalid IPv4 address %q", value)
	}

	*valuePtr = value

	return nil
}

// ValidateIPv6 validates and normalizes an IPv6 address.
func ValidateIPv6(valuePtr *string) error {
	if valuePtr == nil {
		panic("missing valuePtr in ValidateIPv6()")
	}

	value := strings.TrimSpace(*valuePtr)

	ip := net.ParseIP(value)
	if ip == nil {
		return fmt.Errorf("invalid IPv6 address %q", value)
	}

	if ip.To4() != nil {
		return fmt.Errorf("%q is an IPv4 address, not IPv6", value)
	}

	*valuePtr = value

	return nil
}

func ValidateShort(value string) string {
	value = strings.ToLower(value)

	var bld strings.Builder
	dash := false

	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			bld.WriteRune(r)
			dash = false
		} else if !dash && bld.Len() > 0 {
			bld.WriteByte('-')
			dash = true
		}
	}

	return strings.TrimRight(bld.String(), "-")
}
