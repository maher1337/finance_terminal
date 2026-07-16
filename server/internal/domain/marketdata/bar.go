package marketdata

import "time"

// BarInterval is the aggregation period of a historical bar. It is a
// vendor-neutral value object: adapters map it to their own timeframe strings
// (e.g. Alpaca's "1Day"), so the domain never carries a vendor's vocabulary.
type BarInterval string

const (
	Interval5Min  BarInterval = "5min"
	Interval30Min BarInterval = "30min"
	Interval1Hour BarInterval = "1h"
	Interval1Day  BarInterval = "1d"
	Interval1Week BarInterval = "1w"
)

// intervals is the set of supported intervals, used for validation.
var intervals = map[BarInterval]struct{}{
	Interval5Min:  {},
	Interval30Min: {},
	Interval1Hour: {},
	Interval1Day:  {},
	Interval1Week: {},
}

// Valid reports whether the interval is one the domain supports.
func (i BarInterval) Valid() bool {
	_, ok := intervals[i]
	return ok
}

// String returns the interval's canonical token (e.g. "1d").
func (i BarInterval) String() string { return string(i) }

// Bar is a single OHLCV candle over a BarInterval. It is a value object built
// by a provider adapter from historical market data. Prices are exact Money;
// Time is the bar's opening timestamp (UTC), matching vendor convention.
type Bar struct {
	Time   time.Time
	Open   Money
	High   Money
	Low    Money
	Close  Money
	Volume int64
}

// NewBar constructs a Bar from its OHLCV components.
func NewBar(at time.Time, open, high, low, close_ Money, volume int64) Bar {
	return Bar{
		Time:   at,
		Open:   open,
		High:   high,
		Low:    low,
		Close:  close_,
		Volume: volume,
	}
}
