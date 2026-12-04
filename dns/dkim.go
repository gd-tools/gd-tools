package dns

import (
	"context"
)

func SetDKIM(ctx context.Context, opts OptionsDNS, zone, selector, value string) error {
	record := RRecord{
		Prio:  0,
		Value: "v=DKIM1; " + value,
	}

	rrset := RRSet{
		Name:    selector + "._domainkey",
		Type:    RR_TXT,
		Records: []RRecord{record},
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, opts, zone, rrset)
}
