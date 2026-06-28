package marketdata

import "context"

// Provider is the port for an external market-data vendor. Concrete adapters
// live in infrastructure/marketdata (one package per vendor) and implement this
// interface; the domain and application layers depend only on the port, never on
// a concrete vendor. This is what lets us start on a free provider and swap or
// add vendors later without touching domain/application code.
//
// Phase 0 keeps this minimal (identity + health). Phase 1 extends it with
// symbol search and quotes.
type Provider interface {
	// Name identifies the underlying vendor (e.g. "alpaca", "stub").
	Name() string
	// Ping verifies the provider is reachable and configured. It returns a
	// non-nil error when the provider is unavailable.
	Ping(ctx context.Context) error
}
