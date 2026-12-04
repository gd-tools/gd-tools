package dns

import (
	"context"
)

// SetSPF sets an explicit SPF record for an SMTP host.
//
// This is required by modern receivers (Microsoft, Apple, Google)
// who validate SPF against the envelope/HELO domain, not only the From domain.
func SetSPF(ctx context.Context, opts OptionsDNS, zone, name, value string) error {
	record := RRecord{
		Prio:  0,
		Value: value,
	}

	rrset := RRSet{
		Name:    name,
		Type:    RR_TXT,
		Records: []RRecord{record},
		Mode:    RRSetPrefix,
		Prefix:  "v=spf1",
	}

	return ExecuteDNS(ctx, opts, zone, rrset)
}
