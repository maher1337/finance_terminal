// Package stub is a no-network market-data adapter for development and tests.
// It implements domain/marketdata.Provider so the rest of the system can be
// wired and exercised before a real vendor (e.g. Alpaca) is integrated.
package stub

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// Provider is the stub adapter. It is always healthy and makes no external calls,
// returning deterministic canned data so the system can run without vendor keys.
type Provider struct{}

// compile-time assertions that the stub satisfies the domain ports.
var (
	_ marketdata.Provider            = Provider{}
	_ marketdata.InstrumentSearcher  = Provider{}
	_ marketdata.BarProvider         = Provider{}
	_ valuation.FundamentalsProvider = Provider{}
)

// canned is a small, well-known universe the stub can "search" so the symbol
// lookup UI has something to match against without a real vendor.
var canned = []struct {
	symbol, name, exchange string
}{
	{"AAPL", "Apple Inc.", "NASDAQ"},
	{"AMZN", "Amazon.com Inc.", "NASDAQ"},
	{"GOOGL", "Alphabet Inc. Class A", "NASDAQ"},
	{"META", "Meta Platforms Inc.", "NASDAQ"},
	{"MSFT", "Microsoft Corporation", "NASDAQ"},
	{"NFLX", "Netflix Inc.", "NASDAQ"},
	{"NVDA", "NVIDIA Corporation", "NASDAQ"},
	{"TSLA", "Tesla Inc.", "NASDAQ"},
}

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

// intervalStep is the wall-clock duration of one bar at the given interval.
func intervalStep(i marketdata.BarInterval) time.Duration {
	switch i {
	case marketdata.Interval5Min:
		return 5 * time.Minute
	case marketdata.Interval30Min:
		return 30 * time.Minute
	case marketdata.Interval1Hour:
		return time.Hour
	case marketdata.Interval1Week:
		return 7 * 24 * time.Hour
	default: // 1d and anything unrecognized
		return 24 * time.Hour
	}
}

// maxStubBars caps a synthetic series so a wide range can't spin the loop.
const maxStubBars = 5000

// GetBars returns a deterministic synthetic OHLCV series over [start, end) at
// the requested interval, so charts render in development without a vendor. The
// shape is a gentle sine wave seeded by the ticker, giving each symbol its own
// stable curve.
func (Provider) GetBars(_ context.Context, t marketdata.Ticker, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	step := intervalStep(interval)
	seed := tickerSeed(t.String())

	var bars []marketdata.Bar
	i := 0
	for at := start.UTC(); at.Before(end) && i < maxStubBars; at = at.Add(step) {
		// Deterministic wave: base level per symbol, oscillating with the index.
		base := 50.0 + float64(seed%150)
		wave := math.Sin(float64(i)/8) * 5
		open := base + wave
		close_ := base + math.Sin(float64(i+1)/8)*5
		high := math.Max(open, close_) + 1.25
		low := math.Min(open, close_) - 1.25
		vol := int64(500_000 + (seed+i*7)%500_000)

		bars = append(bars, marketdata.NewBar(
			at,
			marketdata.NewMoneyFromFloat(open),
			marketdata.NewMoneyFromFloat(high),
			marketdata.NewMoneyFromFloat(low),
			marketdata.NewMoneyFromFloat(close_),
			vol,
		))
		i++
	}
	return bars, nil
}

// GetFundamentals returns deterministic fake fundamentals derived from the
// ticker. Every figure is positive so all valuation models render in
// development without a vendor.
func (Provider) GetFundamentals(_ context.Context, t marketdata.Ticker) (valuation.Fundamentals, error) {
	seed := tickerSeed(t.String())
	eps := 2 + float64(seed%80)/10    // 2.0 – 9.9
	bvps := 10 + float64(seed%300)/10 // 10.0 – 39.9
	fcf := eps * 1.1                  // stays near earnings
	growth := 2 + float64(seed%13)    // 2 – 14 %/yr
	return valuation.Fundamentals{
		Ticker:               t,
		EPS:                  marketdata.NewMoneyFromFloat(eps),
		BookValuePerShare:    marketdata.NewMoneyFromFloat(bvps),
		FreeCashFlowPerShare: marketdata.NewMoneyFromFloat(fcf),
		EPSGrowth5Y:          growth,
		AsOf:                 time.Unix(0, 0).UTC(),
	}, nil
}

// tickerSeed derives a small stable integer from a symbol.
func tickerSeed(symbol string) int {
	sum := 0
	for _, r := range symbol {
		sum += int(r)
	}
	return sum
}

// SearchInstruments matches the query against the canned universe by symbol or
// name (case-insensitive), ranking symbol-prefix hits first, then returns up to
// limit results. It never calls the network.
func (Provider) SearchInstruments(_ context.Context, query string, limit int) ([]marketdata.Instrument, error) {
	q := strings.ToUpper(strings.TrimSpace(query))
	if q == "" || limit <= 0 {
		return nil, nil
	}

	type scored struct {
		inst marketdata.Instrument
		rank int
	}
	var matches []scored
	for _, c := range canned {
		rank, ok := scoreMatch(c.symbol, c.name, q)
		if !ok {
			continue
		}
		tk, err := marketdata.NewTicker(c.symbol)
		if err != nil {
			continue // canned data is trusted; skip defensively
		}
		matches = append(matches, scored{marketdata.NewInstrument(tk, c.name, c.exchange), rank})
	}

	// Rank first (best match), then symbol for a stable, deterministic order.
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].rank != matches[j].rank {
			return matches[i].rank < matches[j].rank
		}
		return matches[i].inst.Ticker().String() < matches[j].inst.Ticker().String()
	})

	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]marketdata.Instrument, len(matches))
	for i, m := range matches {
		out[i] = m.inst
	}
	return out, nil
}

// scoreMatch ranks how well an instrument matches an upper-cased query: 0 exact
// symbol, 1 symbol prefix, 2 name substring, 3 symbol substring. Returns false
// when there is no match at all.
func scoreMatch(symbol, name, upperQuery string) (int, bool) {
	switch {
	case symbol == upperQuery:
		return 0, true
	case strings.HasPrefix(symbol, upperQuery):
		return 1, true
	case strings.Contains(strings.ToUpper(name), upperQuery):
		return 2, true
	case strings.Contains(symbol, upperQuery):
		return 3, true
	default:
		return 0, false
	}
}
