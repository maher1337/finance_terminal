package stub

import (
	"context"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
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

func TestStubGetQuote(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	q, err := New().GetQuote(context.Background(), tkr)
	if err != nil {
		t.Fatalf("GetQuote() error = %v", err)
	}
	if q.Ticker != tkr {
		t.Errorf("Ticker = %v, want %v", q.Ticker, tkr)
	}
	if q.Change.String() != "1.00" {
		t.Errorf("Change = %q, want %q", q.Change.String(), "1.00")
	}
}
