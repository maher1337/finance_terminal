package marketdata

import "time"

// Quote is a point-in-time snapshot of an instrument's market state. It is a
// value object built by a Provider adapter and returned to query handlers. The
// derived fields (change, percent) are computed in the domain, not the adapter.
type Quote struct {
	Ticker        Ticker
	Last          Money     // latest trade price
	PrevClose     Money     // previous session's closing price
	Volume        int64     // session volume
	Time          time.Time // timestamp of the latest trade
	Change        Money     // Last - PrevClose
	ChangePercent float64   // Change / PrevClose * 100
}

// NewQuote constructs a Quote and computes its derived change fields from last
// and previous-close prices.
func NewQuote(t Ticker, last, prevClose Money, volume int64, at time.Time) Quote {
	q := Quote{
		Ticker:    t,
		Last:      last,
		PrevClose: prevClose,
		Volume:    volume,
		Time:      at,
		Change:    last.Sub(prevClose),
	}
	if !prevClose.IsZero() {
		q.ChangePercent = q.Change.Float64() / prevClose.Float64() * 100
	}
	return q
}
