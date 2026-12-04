package dns

import (
	"fmt"
	"sort"
	"strings"
)

func normalizeZone(zone string) string {
	return strings.ToLower(strings.TrimSuffix(zone, "."))
}

func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || name == "@" {
		return "@"
	}

	// IMPORTANT: name must be relative to the zone, e.g. "www" not "www.example.com"
	return strings.ToLower(strings.TrimSuffix(name, "."))
}

func trimDot(s string) string {
	return strings.TrimSuffix(strings.TrimSpace(s), ".")
}

// normalizeRRSet prepares an RRSet for provider-specific processing.
//
// It must ensure that:
//   - rr.Records contains at least one record
//   - rr.Records are sorted deterministically using the same ordering
//     as records returned by the provider.
//   - rr.Records[i].Text is the canonical comparison form used by checkSame().
func normalizeRRSet(rr RRSet) (RRSet, error) {
	rr.Name = normalizeName(rr.Name)

	out := make([]RRecord, 0, len(rr.Records))
	seen := make(map[string]struct{}, len(rr.Records))

	add := func(v RRecord, key string) {
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, v)
	}

	switch rr.Type {

	case RR_CNAME:
		for _, v := range rr.Records {
			v.Value = strings.TrimSpace(v.Value)
			if v.Value == "" {
				continue
			}
			v.Text = v.Value
			if !strings.HasSuffix(v.Text, ".") {
				v.Text += "."
			}

			add(v, v.Value)
		}
		if len(out) != 1 {
			return RRSet{}, fmt.Errorf("CNAME %q must have exactly one target, got %d", rr.Name, len(out))
		}

	case RR_MX:
		for _, v := range rr.Records {
			if v.Prio <= 0 {
				continue
			}
			v.Value = strings.TrimSpace(v.Value)
			if v.Value == "" {
				continue
			}
			v.Text = fmt.Sprintf("%d %s", v.Prio, v.Value)
			if !strings.HasSuffix(v.Text, ".") {
				v.Text += "."
			}

			add(v, v.Text) // key includes prio
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Prio != out[j].Prio {
				return out[i].Prio < out[j].Prio
			}
			return out[i].Value < out[j].Value
		})

	case RR_TXT:
		for _, v := range rr.Records {
			v.Value = strings.TrimSpace(v.Value)
			if v.Value == "" {
				continue
			}
			v.Text = ValueToChunk(v.Value) // always: canonical 200-byte quoted chunks

			add(v, v.Value) // dedup by semantic value
		}
		sort.Slice(out, func(i, j int) bool {
			return out[i].Value < out[j].Value
		})

	default:
		for _, v := range rr.Records {
			v.Value = strings.TrimSpace(v.Value)
			if v.Value == "" {
				continue
			}
			v.Text = v.Value

			add(v, v.Value)
		}
		sort.Slice(out, func(i, j int) bool {
			return out[i].Value < out[j].Value
		})
	}

	if len(out) == 0 {
		return RRSet{}, fmt.Errorf("RRSet %q has no valid records", rr.Name)
	}
	rr.Records = out

	return rr, nil
}
