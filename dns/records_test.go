package dns

import (
	"slices"
	"testing"
)

func TestRRSetReconciliation(t *testing.T) {
	old := providerRecord{ID: "old", Value: `"v=spf1 " "-all"`, Text: `"v=spf1 -all"`}
	unrelated := providerRecord{ID: "verification", Value: "site-verification=abc", Text: `"site-verification=abc"`}
	wanted := RRecord{Value: "v=spf1 ~all", Text: `"v=spf1 ~all"`}
	existing := []providerRecord{unrelated, old}

	for _, tc := range []struct {
		mode                   RRSetMode
		deleted                []providerRecord
		satisfiedWithUnrelated bool
	}{
		{RRSetReplace, existing, false},
		{RRSetMerge, nil, true},
		{RRSetPrefix, []providerRecord{old}, true},
	} {
		t.Run(string(tc.mode), func(t *testing.T) {
			rr := RRSet{Name: "@", Type: RR_TXT, Mode: tc.mode, Prefix: "v=spf1", Records: []RRecord{wanted}}
			if err := validateRRSetMode(rr); err != nil {
				t.Fatal(err)
			}
			if rrSetIsSatisfied(rr, existing) {
				t.Fatal("outdated records satisfy the request")
			}
			if got := providerRecordsToDelete(rr, existing); !slices.Equal(got, tc.deleted) {
				t.Errorf("records to delete = %+v, want %+v", got, tc.deleted)
			}
			if got := providerRecordsToCreate(rr, existing); !slices.Equal(got, rr.Records) {
				t.Errorf("records to create = %+v, want %+v", got, rr.Records)
			}

			current := []providerRecord{unrelated, {Value: wanted.Value, Text: wanted.Text}}
			if got := rrSetIsSatisfied(rr, current); got != tc.satisfiedWithUnrelated {
				t.Errorf("current set with unrelated record satisfies request = %t", got)
			}
			if tc.mode == RRSetMerge && len(providerRecordsToCreate(rr, current)) != 0 {
				t.Error("merge would recreate a present record")
			}
		})
	}
}

func TestValidateRRSetMode(t *testing.T) {
	for _, rr := range []RRSet{
		{Mode: "unknown"},
		{Mode: RRSetPrefix, Prefix: " "},
		{Mode: RRSetPrefix, Prefix: "v=spf1", Records: []RRecord{{Value: "verification"}}},
	} {
		if err := validateRRSetMode(rr); err == nil {
			t.Errorf("accepted invalid RRSet %+v", rr)
		}
	}
}
