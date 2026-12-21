package dns

import (
	"context"
)

// SetSTS announces the MTA-STS policy for the given domain.
func SetSTS(ctx context.Context, provider, zone string) error {
	if err := stsInfo(ctx, provider, zone); err != nil {
		return err
	}

	if err := stsReport(ctx, provider, zone); err != nil {
		return err
	}

	return nil
}

func stsInfo(ctx context.Context, provider, zone string) error {
	record := RRecord{
		Prio:  0,
		Value: "v=STSv1; id=20250724-1", // My birthday, in gd-tools first year :-)
	}

	rrset := RRSet{
		Name:    "_mta-sts",
		Type:    RR_TXT,
		Records: []RRecord{record},
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, provider, zone, rrset)
}

func stsReport(ctx context.Context, provider, zone string) error {
	record := RRecord{
		Prio:  0,
		Value: "v=TLSRPTv1; rua=mailto:postmaster@" + zone,
	}

	rrset := RRSet{
		Name:    "_smtp._tls",
		Type:    RR_TXT,
		Records: []RRecord{record},
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, provider, zone, rrset)
}
