package stub

import (
	"context"
	"testing"
)

func TestStubProvider(t *testing.T) {
	p := New()

	if got := p.Name(); got != "stub" {
		t.Errorf("Name() = %q, want %q", got, "stub")
	}
	if err := p.Ping(context.Background()); err != nil {
		t.Errorf("Ping() error = %v, want nil", err)
	}
}
