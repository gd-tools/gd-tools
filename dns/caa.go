package dns

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// SetCAA creates or updates the CAA RRSet for a domain.
func SetCAA(ctx context.Context, opts OptionsDNS, zone, caa string) error {
	if caa == "" {
		return nil
	}

	values := strings.Split(caa, ",")
	sort.Strings(values)

	var records []RRecord
	for _, value := range values {
		record := RRecord{
			Prio:  0,
			Value: fmt.Sprintf(`0 issue "%s"`, value),
		}
		records = append(records, record)
	}

	rrset := RRSet{
		Name:    "@",
		Type:    RR_CAA,
		Records: records,
		Mode:    RRSetReplace,
	}

	return ExecuteDNS(ctx, opts, zone, rrset)
}
