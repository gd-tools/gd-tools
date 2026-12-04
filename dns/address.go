package dns

import (
	"context"
	"fmt"
)

// SetA creates or updates an A record for the given name.
//
// The name is relative to the zone, for example:
//
//	"@"
//	"www"
//	"mail"
func SetA(ctx context.Context, opts OptionsDNS, zone, name, ip string) error {
	if ip == "" {
		return fmt.Errorf("missing IPv4 address in %s for %q", zone, name)
	}

	rrset := addressRRSet(name, RR_A, ip)

	return ExecuteDNS(ctx, opts, zone, rrset)
}

// SetAAAA creates or updates an AAAA record for the given name.
//
// The name is relative to the zone, for example:
//
//	"@"
//	"www"
//	"mail"
func SetAAAA(ctx context.Context, opts OptionsDNS, zone, name, ip string) error {
	if ip == "" {
		return fmt.Errorf("missing IPv6 address in %s for %q", zone, name)
	}

	rrset := addressRRSet(name, RR_AAAA, ip)

	return ExecuteDNS(ctx, opts, zone, rrset)
}

// SetCNAME creates or updates a CNAME record for the given name.
//
// The fqdn value should be the canonical target host name.
func SetCNAME(ctx context.Context, opts OptionsDNS, zone, name, fqdn string) error {
	if fqdn == "" {
		return fmt.Errorf("missing target FQDN in %s for %q", zone, name)
	}

	rrset := addressRRSet(name, RR_CNAME, fqdn)

	return ExecuteDNS(ctx, opts, zone, rrset)
}

// addressRRSet creates a single-record RRSet for address-like records.
func addressRRSet(name string, rrtype RRSetType, value string) RRSet {
	record := RRecord{
		Prio:  0,
		Value: value,
	}

	return RRSet{
		Name:    name,
		Type:    rrtype,
		Records: []RRecord{record},
		Mode:    RRSetReplace,
	}
}
