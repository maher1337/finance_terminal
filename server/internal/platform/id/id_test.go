package id

import (
	"regexp"
	"testing"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUIDv4Format(t *testing.T) {
	got := New()
	if !uuidV4.MatchString(got) {
		t.Errorf("New() = %q, not a v4 UUID", got)
	}
}

func TestNewUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		v := New()
		if seen[v] {
			t.Fatalf("collision on %q", v)
		}
		seen[v] = true
	}
}
