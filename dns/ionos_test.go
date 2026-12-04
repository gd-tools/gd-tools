package dns

import (
	"slices"
	"testing"
)

func TestIonosProviderRecords(t *testing.T) {
	zone := &ionosZone{Name: "example.test", Records: []ionosRecord{
		{ID: "backup", Name: "example.test", Type: "MX", Value: "backup.example.test.", Prio: 20},
		{ID: "disabled", Name: "example.test", Type: "MX", Value: "disabled.example.test", Prio: 5, Disabled: true},
		{ID: "other-name", Name: "sub.example.test", Type: "MX", Value: "other.example.test", Prio: 5},
		{ID: "other-type", Name: "example.test", Type: "TXT", Value: "verification"},
		{ID: "primary", Name: "EXAMPLE.TEST.", Type: "mx", Value: " primary.example.test ", Prio: 10},
	}}
	want := []providerRecord{
		{ID: "primary", Value: "primary.example.test", Text: "10 primary.example.test.", Prio: 10},
		{ID: "backup", Value: "backup.example.test", Text: "20 backup.example.test.", Prio: 20},
	}
	if got := ionosProviderRecords(zone, RRSet{Name: "@", Type: RR_MX}); !slices.Equal(got, want) {
		t.Errorf("IONOS MX records = %+v, want %+v", got, want)
	}
}
