package cache

import (
	"context"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// BarStore is the persistence port the BarCache needs. The postgres adapter
// satisfies it; tests use an in-memory fake. Defined here (consumer-side) so the
// decorator doesn't depend on a concrete store.
type BarStore interface {
	// Bars returns stored bars for [start, end) in ascending time order.
	Bars(ctx context.Context, symbol string, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error)
	// UpsertBars inserts or updates bars keyed by (symbol, interval, time).
	UpsertBars(ctx context.Context, symbol string, interval marketdata.BarInterval, bars []marketdata.Bar) error
}

// BarCache decorates a BarProvider with a persistent store. For daily/weekly
// intervals it serves the settled (closed) portion of a window from the store
// and always re-fetches a trailing window from the provider, so the still-
// forming most-recent bar is never served stale; the fresh tail is upserted so
// the store stays current. Intraday intervals bypass the cache entirely — their
// windows are small and every bar is recent/volatile. If the store is
// unavailable or missing coverage, it falls back to the provider so reads never
// break.
type BarCache struct {
	inner marketdata.BarProvider
	store BarStore
}

// compile-time assertion that the cache satisfies the domain port it wraps.
var _ marketdata.BarProvider = (*BarCache)(nil)

// NewBarCache wraps inner with a store-backed cache.
func NewBarCache(inner marketdata.BarProvider, store BarStore) *BarCache {
	return &BarCache{inner: inner, store: store}
}

// tailWindow is how much of the recent end of a range is always re-fetched live
// (never served from the store), covering the forming bar and any late data.
// coverageTolerance absorbs weekend/holiday gaps when checking whether stored
// data spans the requested closed window.
func cachePolicy(i marketdata.BarInterval) (tailWindow, coverageTolerance time.Duration, cacheable bool) {
	switch i {
	case marketdata.Interval1Day:
		return 5 * 24 * time.Hour, 5 * 24 * time.Hour, true
	case marketdata.Interval1Week:
		return 14 * 24 * time.Hour, 14 * 24 * time.Hour, true
	default: // intraday: not cached
		return 0, 0, false
	}
}

// GetBars serves cacheable intervals from the store plus a fresh tail, and
// passes intraday intervals straight through to the provider.
func (c *BarCache) GetBars(ctx context.Context, t marketdata.Ticker, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	tailWindow, tol, cacheable := cachePolicy(interval)
	if !cacheable {
		return c.inner.GetBars(ctx, t, interval, start, end)
	}

	symbol := t.String()
	cutoff := end.Add(-tailWindow)
	if cutoff.Before(start) {
		cutoff = start
	}

	stored, err := c.store.Bars(ctx, symbol, interval, start, cutoff)
	if err != nil {
		// Store unavailable — don't break reads; serve entirely from the provider.
		return c.inner.GetBars(ctx, t, interval, start, end)
	}

	if !covers(stored, start, cutoff, tol) {
		// Cold or incomplete closed window: fetch the whole range, persist, return.
		all, err := c.inner.GetBars(ctx, t, interval, start, end)
		if err != nil {
			return nil, err
		}
		_ = c.store.UpsertBars(ctx, symbol, interval, all) // best-effort
		return all, nil
	}

	// Warm: settled bars from the store + a freshly fetched tail.
	tail, err := c.inner.GetBars(ctx, t, interval, cutoff, end)
	if err != nil {
		return nil, err
	}
	_ = c.store.UpsertBars(ctx, symbol, interval, tail) // best-effort

	merged := make([]marketdata.Bar, 0, len(stored)+len(tail))
	merged = append(merged, stored...)
	merged = append(merged, tail...)
	return merged, nil
}

// covers reports whether stored bars span the requested closed window
// [start, cutoff) within a gap tolerance (for weekends/holidays). An empty or
// too-narrow set is treated as not covered, triggering a full backfill.
func covers(stored []marketdata.Bar, start, cutoff time.Time, tol time.Duration) bool {
	if len(stored) == 0 {
		return false
	}
	if stored[0].Time.After(start.Add(tol)) {
		return false // doesn't reach back to the window start
	}
	if stored[len(stored)-1].Time.Before(cutoff.Add(-tol)) {
		return false // doesn't reach up to the cutoff
	}
	return true
}
