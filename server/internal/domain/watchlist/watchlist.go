// Package watchlist is the domain for user watchlists: the Watchlist aggregate,
// its identity value object, and the repository port. It depends only on the
// marketdata domain (for Ticker) — never on application or infrastructure.
package watchlist

import (
	"errors"
	"strings"

	"finance-terminal/server/internal/domain/marketdata"
)

// Domain errors for the Watchlist aggregate.
var (
	ErrEmptyID          = errors.New("watchlist: id is empty")
	ErrNameEmpty        = errors.New("watchlist: name is empty")
	ErrNameTooLong      = errors.New("watchlist: name exceeds 100 characters")
	ErrDuplicateSymbol  = errors.New("watchlist: symbol already in watchlist")
	ErrSymbolNotPresent = errors.New("watchlist: symbol not in watchlist")
)

// maxNameLen bounds a watchlist name so the UI and storage stay sane.
const maxNameLen = 100

// ID is a Watchlist's identity — an opaque, non-empty string (a UUID in
// practice). It is a value object; an invalid ID cannot be constructed.
type ID struct{ v string }

// NewID validates a raw identifier into an ID.
func NewID(raw string) (ID, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ID{}, ErrEmptyID
	}
	return ID{v: s}, nil
}

// String returns the identifier.
func (id ID) String() string { return id.v }

// IsZero reports whether the ID is the zero value.
func (id ID) IsZero() bool { return id.v == "" }

// Watchlist is the aggregate root: a named, ordered set of unique tickers.
// Invariants (non-empty name, no duplicate symbols) are enforced here, never in
// handlers or storage.
type Watchlist struct {
	id      ID
	name    string
	symbols []marketdata.Ticker
}

// New creates a Watchlist with a validated name and no symbols.
func New(id ID, name string) (*Watchlist, error) {
	if id.IsZero() {
		return nil, ErrEmptyID
	}
	n, err := normalizeName(name)
	if err != nil {
		return nil, err
	}
	return &Watchlist{id: id, name: n}, nil
}

// Reconstitute rebuilds a Watchlist from persisted state without re-validating.
// It is for repositories loading a known-good aggregate, not for creating one.
func Reconstitute(id ID, name string, symbols []marketdata.Ticker) *Watchlist {
	cp := make([]marketdata.Ticker, len(symbols))
	copy(cp, symbols)
	return &Watchlist{id: id, name: name, symbols: cp}
}

// ID returns the aggregate identity.
func (w *Watchlist) ID() ID { return w.id }

// Name returns the watchlist name.
func (w *Watchlist) Name() string { return w.name }

// Symbols returns a copy of the ordered symbols, so callers can't mutate
// aggregate state directly.
func (w *Watchlist) Symbols() []marketdata.Ticker {
	cp := make([]marketdata.Ticker, len(w.symbols))
	copy(cp, w.symbols)
	return cp
}

// Rename changes the watchlist name after validation.
func (w *Watchlist) Rename(name string) error {
	n, err := normalizeName(name)
	if err != nil {
		return err
	}
	w.name = n
	return nil
}

// Add appends a ticker, rejecting a duplicate.
func (w *Watchlist) Add(t marketdata.Ticker) error {
	for _, s := range w.symbols {
		if s == t {
			return ErrDuplicateSymbol
		}
	}
	w.symbols = append(w.symbols, t)
	return nil
}

// Remove deletes a ticker, preserving order, or errors if it is absent.
func (w *Watchlist) Remove(t marketdata.Ticker) error {
	for i, s := range w.symbols {
		if s == t {
			w.symbols = append(w.symbols[:i], w.symbols[i+1:]...)
			return nil
		}
	}
	return ErrSymbolNotPresent
}

func normalizeName(name string) (string, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		return "", ErrNameEmpty
	}
	if len(n) > maxNameLen {
		return "", ErrNameTooLong
	}
	return n, nil
}
