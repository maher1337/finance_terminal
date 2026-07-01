// Package stub is a no-network market-data adapter for development and tests.
// It implements domain/marketdata.Provider so the rest of the system can be
// wired and exercised before a real vendor (e.g. Alpaca) is integrated.
package stub

import (
	"context"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// Provider is the stub adapter. It is always healthy and makes no external calls,
// returning deterministic canned data so the system can run without vendor keys.
type Provider struct{}

// compile-time assertion that the stub satisfies the domain port.
var _ marketdata.Provider = Provider{}

// New constructs the stub provider.
func New() Provider { return Provider{} }

// Name identifies this adapter.
func (Provider) Name() string { return "stub" }

// Ping always succeeds — the stub has nothing to reach.
func (Provider) Ping(context.Context) error { return nil }

// GetQuote returns a deterministic fake quote derived from the ticker so the UI
// has something to render in development without a real provider.
func (Provider) GetQuote(_ context.Context, t marketdata.Ticker) (marketdata.Quote, error) {
	last := marketdata.NewMoneyFromFloat(100)
	prevClose := marketdata.NewMoneyFromFloat(99)
	return marketdata.NewQuote(t, last, prevClose, 1_000_000, time.Unix(0, 0).UTC()), nil
}
