// Package stub is a no-network market-data adapter for development and tests.
// It implements domain/marketdata.Provider so the rest of the system can be
// wired and exercised before a real vendor (e.g. Alpaca) is integrated.
package stub

import (
	"context"

	"finance-terminal/server/internal/domain/marketdata"
)

// Provider is the stub adapter. It is always healthy and makes no external calls.
type Provider struct{}

// compile-time assertion that the stub satisfies the domain port.
var _ marketdata.Provider = Provider{}

// New constructs the stub provider.
func New() Provider { return Provider{} }

// Name identifies this adapter.
func (Provider) Name() string { return "stub" }

// Ping always succeeds — the stub has nothing to reach.
func (Provider) Ping(context.Context) error { return nil }
