package marketdata

import (
	"context"
	"errors"
)

// ErrSymbolNotFound is returned by a Provider when no data exists for a ticker.
var ErrSymbolNotFound = errors.New("marketdata: symbol not found")

// Provider is the port for an external market-data vendor. Concrete adapters
// live in infrastructure/marketdata (one package per vendor) and implement this
// interface; the domain and application layers depend only on the port, never on
// a concrete vendor. This is what lets us start on a free provider and swap or
// add vendors later without touching domain/application code.
type Provider interface {
	// Name identifies the underlying vendor (e.g. "alpaca", "stub").
	Name() string
	// Ping verifies the provider is reachable and configured. It returns a
	// non-nil error when the provider is unavailable.
	Ping(ctx context.Context) error
	// GetQuote returns the latest quote snapshot for a ticker. It returns
	// ErrSymbolNotFound when the vendor has no data for the symbol.
	GetQuote(ctx context.Context, t Ticker) (Quote, error)
}
