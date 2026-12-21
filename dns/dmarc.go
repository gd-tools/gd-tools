package dns

import (
	"context"
)

// SetDMARC creates or updates the DMARC RRSet for a domain.
func SetDMARC(ctx context.Context, provider, zone, dmarc string) error {
	record := RRecord{
		Prio:  0,
		Value: dmarc,
	}

	rrset := RRSet{
		Name:    "_dmarc",
		Type:    RR_TXT,
		Records: []RRecord{record},
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, provider, zone, rrset)
}
