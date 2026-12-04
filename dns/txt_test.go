package dns

import (
	"strconv"
	"strings"
	"testing"
)

func TestTXTChunkRoundTrip(t *testing.T) {
	value := strings.Repeat("a", 199) + "ä" + `quote" and backslash\` + strings.Repeat("z", 200)
	wire := ValueToChunk(value)
	if got := ChunkToValue(wire); got != value {
		t.Fatalf("TXT round trip = %q, want %q", got, value)
	}

	chunks := strings.Fields(ValueToChunk(strings.Repeat("a", 401)))
	if len(chunks) != 3 || chunks[0] != strconv.Quote(strings.Repeat("a", 200)) || chunks[2] != `"a"` {
		t.Errorf("unexpected TXT chunk boundaries: %q", chunks)
	}
}

func TestTXTCanonicalComparison(t *testing.T) {
	for _, input := range []string{` "v=spf1 " "-all" `, "v=spf1 -all"} {
		if got := canonTXTWire(input); got != `"v=spf1 -all"` {
			t.Errorf("canonical TXT for %q = %q", input, got)
		}
	}
	if got := ChunkToValue(`"unterminated`); got != `"unterminated` {
		t.Errorf("malformed TXT fallback = %q", got)
	}
}
