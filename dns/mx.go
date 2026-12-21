package dns

import (
	"context"
)

type MX struct {
	Prio int    `json:"prio"`
	FQDN string `json:"fqdn"`
}

// SetMX creates or updates the MX RRSet for a domain.
func SetMX(ctx context.Context, provider, zone string, records []RRecord) error {
	rrset := RRSet{
		Name:    "@",
		Type:    RR_MX,
		Records: records,
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, provider, zone, rrset)
}
