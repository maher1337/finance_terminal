package marketdata

import (
	"context"
	"errors"
	"time"
)

// ErrSymbolNotFound is returned by a Provider when no data exists for a ticker.
var ErrSymbolNotFound = errors.New("marketdata: symbol not found")

// ErrRateLimited is returned when the upstream vendor rejects a request because
// its rate limit has been exceeded. Callers may back off and retry.
var ErrRateLimited = errors.New("marketdata: rate limited by provider")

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

// BarProvider is the port for historical OHLCV data. Like search, it is a
// distinct capability from live quotes: a vendor may offer one without the
// other. Adapters return bars in ascending time order for the half-open range
// [start, end), aggregated at the requested interval.
type BarProvider interface {
	// GetBars returns historical bars for a ticker at the given interval over
	// [start, end). It returns ErrSymbolNotFound when the vendor has no data for
	// the symbol, and ErrRateLimited when throttled.
	GetBars(ctx context.Context, t Ticker, interval BarInterval, start, end time.Time) ([]Bar, error)
}

// InstrumentSearcher is the port for looking up instruments by a free-text
// query (symbol or company name) — the terminal's primary navigation. It is a
// separate capability from Provider because it serves reference data, not
// pricing; a vendor may support one without the other. Adapters return matches
// ordered best-first and capped at limit.
type InstrumentSearcher interface {
	// SearchInstruments returns instruments matching query, best match first,
	// at most limit results. An empty query yields no results (not an error).
	SearchInstruments(ctx context.Context, query string, limit int) ([]Instrument, error)
}
