package dns

import (
	"slices"
	"testing"
)

func TestNormalizeRRSet(t *testing.T) {
	for _, tc := range []struct {
		kind        RRSetType
		input, want []RRecord
	}{
		{RR_A, []RRecord{{Value: "192.0.2.2 "}, {Value: ""}, {Value: "192.0.2.1"}, {Value: "192.0.2.2"}}, []RRecord{{Value: "192.0.2.1", Text: "192.0.2.1"}, {Value: "192.0.2.2", Text: "192.0.2.2"}}},
		{RR_CNAME, []RRecord{{Value: " target.example.test "}}, []RRecord{{Value: "target.example.test", Text: "target.example.test."}}},
		{RR_MX, []RRecord{{Prio: 20, Value: "backup.example.test"}, {Prio: 10, Value: "mail.example.test"}, {Prio: 10, Value: "mail.example.test."}}, []RRecord{{Prio: 10, Value: "mail.example.test", Text: "10 mail.example.test."}, {Prio: 20, Value: "backup.example.test", Text: "20 backup.example.test."}}},
		{RR_TXT, []RRecord{{Value: " z "}, {Value: "a"}, {Value: "z"}}, []RRecord{{Value: "a", Text: `"a"`}, {Value: "z", Text: `"z"`}}},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			rr, err := normalizeRRSet(RRSet{Name: " WWW. ", Type: tc.kind, Mode: RRSetReplace, Records: tc.input})
			if err != nil {
				t.Fatal(err)
			}
			if rr.Name != "www" || rr.Mode != RRSetReplace || !slices.Equal(rr.Records, tc.want) {
				t.Errorf("normalized = %+v, want www with %+v", rr, tc.want)
			}
		})
	}
}

func TestNormalizeRRSetRejectsInvalidRecords(t *testing.T) {
	for _, rr := range []RRSet{
		{Type: RR_A, Records: []RRecord{{Value: " "}}},
		{Type: RR_CNAME},
		{Type: RR_CNAME, Records: []RRecord{{Value: "one.example.test"}, {Value: "two.example.test"}}},
	} {
		if _, err := normalizeRRSet(rr); err == nil {
			t.Errorf("accepted invalid RRSet %+v", rr)
		}
	}
}
