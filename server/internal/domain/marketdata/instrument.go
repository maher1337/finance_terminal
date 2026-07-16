package marketdata

import "strings"

// Instrument is reference data for a tradable equity: its symbol plus the
// descriptive metadata used to find and identify it. It is a value object —
// immutable and compared by value — constructed via NewInstrument so its Ticker
// is always valid. This is distinct from a Quote (pricing): an Instrument
// answers "what is this symbol", a Quote answers "what is it worth now".
type Instrument struct {
	ticker   Ticker
	name     string
	exchange string
}

// NewInstrument builds an Instrument from an already-validated Ticker and its
// descriptive metadata (both trimmed). The Ticker carries the validation
// guarantee, so this constructor cannot fail.
func NewInstrument(t Ticker, name, exchange string) Instrument {
	return Instrument{
		ticker:   t,
		name:     strings.TrimSpace(name),
		exchange: strings.TrimSpace(exchange),
	}
}

// Ticker returns the instrument's validated symbol.
func (i Instrument) Ticker() Ticker { return i.ticker }

// Name returns the human-readable company/security name (may be empty).
func (i Instrument) Name() string { return i.name }

// Exchange returns the listing exchange (e.g. "NASDAQ", may be empty).
func (i Instrument) Exchange() string { return i.exchange }

// IsZero reports whether the Instrument is the empty/zero value.
func (i Instrument) IsZero() bool { return i.ticker.IsZero() }
