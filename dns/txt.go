package dns

import (
	"strconv"
	"strings"
)

// ValueToChunk converts a TXT value (unquoted, logical full string) into a
// provider-friendly chunked representation: `"part1" "part2" ...`.
// Each part is at most 200 bytes before quoting/escaping.
// This keeps you safely below the DNS 255-byte per character-string limit.
func ValueToChunk(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	const max = 200
	b := []byte(value)

	parts := make([]string, 0, (len(b)/max)+1)
	for len(b) > 0 {
		n := max
		if len(b) < n {
			n = len(b)
		}
		parts = append(parts, strconv.Quote(string(b[:n])))
		b = b[n:]
	}

	return strings.Join(parts, " ")
}

// ChunkToValue converts a chunked TXT representation (`"p1" "p2" ...`) back
// into the logical full string by unquoting each chunk and concatenating.
// If the input does not look like chunked quoted strings, it is returned trimmed.
// This is useful for canonical comparisons (no-op detection).
func ChunkToValue(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	// If it doesn't start with a quote, treat it as plain value.
	if !strings.HasPrefix(s, "\"") {
		return s
	}

	var out strings.Builder
	for {
		s = strings.TrimSpace(s)
		if s == "" {
			break
		}
		if s[0] != '"' {
			// Unexpected format; fall back.
			return strings.TrimSpace(s)
		}

		// Scan to the end quote, honoring backslash escapes.
		i := 1
		esc := false
		for i < len(s) {
			c := s[i]
			if esc {
				esc = false
				i++
				continue
			}
			if c == '\\' {
				esc = true
				i++
				continue
			}
			if c == '"' {
				break
			}
			i++
		}
		if i >= len(s) || s[i] != '"' {
			return strings.TrimSpace(s) // broken input
		}

		token := s[:i+1] // includes closing quote
		unq, err := strconv.Unquote(token)
		if err != nil {
			return strings.TrimSpace(s)
		}
		out.WriteString(unq)

		s = s[i+1:] // consume token
	}

	return out.String()
}

func canonTXTWire(s string) string {
	return ValueToChunk(ChunkToValue(strings.TrimSpace(s)))
}
