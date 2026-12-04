package foundation

import (
	"testing"
)

func TestDefaults(t *testing.T) {
	if Version == "" {
		t.Fatal("Version must not be empty")
	}
	if Date == "" {
		t.Fatal("Date must not be empty")
	}
}
