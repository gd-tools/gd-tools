package dns

import (
	"fmt"
	"strings"
)

// RRSetMode is needed for handling Apex records.
type RRSetMode string

const (
	RRSetReplace RRSetMode = "replace"
	RRSetMerge   RRSetMode = "merge"
	RRSetPrefix  RRSetMode = "prefix"
)

// RRSetType lists the recognized DNS record types.
type RRSetType string

const (
	RR_A     RRSetType = "A"
	RR_AAAA  RRSetType = "AAAA"
	RR_CNAME RRSetType = "CNAME"
	RR_MX    RRSetType = "MX"
	RR_TXT   RRSetType = "TXT"
	RR_CAA   RRSetType = "CAA"

	StandardTTL = 3600
)

// RRecord describes one logical DNS record entry.
//
// Value is the logical provider-independent value.
// Text is the normalized physical/provider-style representation used
// for canonical comparison across providers.
// Prio is used for record types such as MX.
type RRecord struct {
	Prio  int
	Value string
	Text  string
}

// RRSet describes one DNS RRSet for a relative name inside a zone.
//
// Name examples:
//
//	"@"
//	"www"
//	"_dmarc"
//	"selector._domainkey"
type RRSet struct {
	Name    string
	Type    RRSetType
	Records []RRecord

	Mode   RRSetMode
	Prefix string
}

func (rr RRSet) String() string {
	var values []string

	for _, rec := range rr.Records {
		value := rec.Value

		if rr.Type == RR_MX {
			value = fmt.Sprintf("%d %s", rec.Prio, value)
		}
		if len(value) > 60 {
			value = value[:60] + "..."
		}

		values = append(values, value)
	}

	return fmt.Sprintf("T=%q N=%q V=%q",
		rr.Type,
		rr.Name,
		strings.Join(values, " | "),
	)
}

// providerRecord is the normalized representation of an existing record
// returned by a DNS provider.
//
// Text must use the same canonical representation as RRecord.Text:
//
//   - CNAME: target.example.com.
//   - MX:    10 mail.example.com.
//   - TXT:   "canonical quoted chunks"
//   - other: provider-independent value
//
// ID is provider-specific and is used when deleting an existing record.
// Value contains the logical provider-independent value.
type providerRecord struct {
	ID    string
	Value string
	Text  string
	Prio  int
}

// validateRRSetMode verifies the mode-specific RRSet properties.
func validateRRSetMode(rr RRSet) error {
	switch rr.Mode {
	case RRSetReplace, RRSetMerge:
		return nil

	case RRSetPrefix:
		if strings.TrimSpace(rr.Prefix) == "" {
			return fmt.Errorf("RRSetPrefix requires a prefix for %s %q", rr.Type, rr.Name)
		}

		for _, rec := range rr.Records {
			if !recordValueHasPrefix(rec.Value, rr.Prefix) {
				return fmt.Errorf("%s record %q does not match managed prefix %q", rr.Type, rec.Value, rr.Prefix)
			}
		}

		return nil

	default:
		return fmt.Errorf("unsupported RRSet mode %q for %s %q", rr.Mode, rr.Type, rr.Name)
	}
}

// rrSetIsSatisfied reports whether the existing provider records already
// contain the requested state.
//
// Replace compares the complete RRSet.
// Merge succeeds when every desired record is present.
// Prefix compares only records whose logical value has the managed prefix.
//
// TTL differences are intentionally ignored.
func rrSetIsSatisfied(rr RRSet, existing []providerRecord) bool {
	switch rr.Mode {
	case RRSetReplace:
		return providerRecordsEqual(existing, rr.Records)

	case RRSetMerge:
		return len(missingProviderRecords(existing, rr.Records)) == 0

	case RRSetPrefix:
		managed := providerRecordsWithPrefix(existing, rr.Prefix)
		return providerRecordsEqual(managed, rr.Records)

	default:
		return false
	}
}

// providerRecordsToDelete returns the existing records that may be removed.
//
// Replace owns the complete RRSet.
// Merge never deletes records.
// Prefix owns only records matching the configured logical value prefix.
func providerRecordsToDelete(rr RRSet, existing []providerRecord) []providerRecord {
	switch rr.Mode {
	case RRSetReplace:
		return existing

	case RRSetMerge:
		return nil

	case RRSetPrefix:
		return providerRecordsWithPrefix(existing, rr.Prefix)

	default:
		return nil
	}
}

// providerRecordsToCreate returns the desired records that must be created.
//
// Replace and Prefix recreate the complete managed record set after deletion.
// Merge creates only records that are not already present.
func providerRecordsToCreate(rr RRSet, existing []providerRecord) []RRecord {
	switch rr.Mode {
	case RRSetReplace, RRSetPrefix:
		return rr.Records

	case RRSetMerge:
		return missingProviderRecords(existing, rr.Records)

	default:
		return nil
	}
}

// providerRecordsWithPrefix returns existing records belonging to a managed
// logical value prefix group.
func providerRecordsWithPrefix(records []providerRecord, prefix string) []providerRecord {
	matched := make([]providerRecord, 0, len(records))

	for _, rec := range records {
		if recordValueHasPrefix(rec.Value, prefix) {
			matched = append(matched, rec)
		}
	}

	return matched
}

// recordValueHasPrefix checks a logical provider-independent record value.
//
// Quoted or chunked TXT values are converted back into their logical value
// before matching.
func recordValueHasPrefix(value, prefix string) bool {
	value = ChunkToValue(strings.TrimSpace(value))
	prefix = strings.TrimSpace(prefix)

	return strings.HasPrefix(value, prefix)
}

// providerRecordsEqual compares existing provider records with normalized
// desired records by their canonical Text representation.
//
// The records are expected to use deterministic ordering, as produced by
// normalizeRRSet() and the provider-specific record loader.
func providerRecordsEqual(existing []providerRecord, wanted []RRecord) bool {
	if len(existing) != len(wanted) {
		return false
	}

	for i := range wanted {
		if existing[i].Text != wanted[i].Text {
			return false
		}
	}

	return true
}

// missingProviderRecords returns desired records that are not already present.
func missingProviderRecords(existing []providerRecord, wanted []RRecord) []RRecord {
	have := make(map[string]struct{}, len(existing))

	for _, rec := range existing {
		have[rec.Text] = struct{}{}
	}

	missing := make([]RRecord, 0, len(wanted))

	for _, rec := range wanted {
		if _, ok := have[rec.Text]; ok {
			continue
		}

		missing = append(missing, rec)
	}

	return missing
}
