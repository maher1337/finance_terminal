// Package marketdata is the domain for market data: entities, value objects,
// and the ports (interfaces) that outer layers implement. It imports nothing
// from application, infrastructure, or interfaces — this is the load-bearing
// rule of our DDD layering.
package marketdata

import (
	"errors"
	"regexp"
	"strings"
)

// Ticker is a validated, normalized equity symbol. It is a value object:
// immutable, compared by value, and only constructible through NewTicker so an
// invalid Ticker cannot exist in the domain.
type Ticker struct {
	symbol string
}

// Domain validation errors for Ticker.
var (
	ErrEmptyTicker   = errors.New("marketdata: ticker is empty")
	ErrInvalidTicker = errors.New("marketdata: ticker contains invalid characters")
)

// tickerPattern allows an uppercase leading letter followed by up to nine more
// letters, digits, dots, or hyphens (e.g. AAPL, BRK.B, RDS-A).
var tickerPattern = regexp.MustCompile(`^[A-Z][A-Z0-9.\-]{0,9}$`)

// NewTicker validates and normalizes a raw symbol (trimmed, upper-cased) into a
// Ticker, or returns a domain error.
func NewTicker(raw string) (Ticker, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return Ticker{}, ErrEmptyTicker
	}
	if !tickerPattern.MatchString(s) {
		return Ticker{}, ErrInvalidTicker
	}
	return Ticker{symbol: s}, nil
}

// String returns the normalized symbol.
func (t Ticker) String() string { return t.symbol }

// IsZero reports whether the Ticker is the empty/zero value.
func (t Ticker) IsZero() bool { return t.symbol == "" }
