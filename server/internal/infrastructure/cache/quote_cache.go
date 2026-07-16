// Package cache holds caching adapters that decorate domain ports. A cache is
// an infrastructure concern: it implements the same domain port as the adapter
// it wraps, so the application layer is unaware it exists. Wrapping happens at
// the composition root.
package cache

import (
	"context"
	"sync"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// QuoteCache decorates a marketdata.Provider with a short per-symbol TTL cache
// for quotes. It shields the upstream vendor from bursts and repeated lookups
// of the same symbol (e.g. several panels showing AAPL, or a polling client),
// which also keeps us under provider rate limits. Ping and Name delegate to the
// wrapped provider unchanged. Only successful quotes are cached — errors always
// pass through so a transient failure is never sticky.
type QuoteCache struct {
	inner marketdata.Provider
	ttl   time.Duration
	now   func() time.Time

	mu      sync.Mutex
	entries map[string]cachedQuote
}

type cachedQuote struct {
	quote     marketdata.Quote
	expiresAt time.Time
}

// compile-time assertion that the cache satisfies the domain port it wraps.
var _ marketdata.Provider = (*QuoteCache)(nil)

// Option configures a QuoteCache.
type Option func(*QuoteCache)

// WithClock overrides the time source (used in tests).
func WithClock(now func() time.Time) Option {
	return func(c *QuoteCache) { c.now = now }
}

// NewQuoteCache wraps inner with a TTL cache. A ttl <= 0 disables caching: every
// call delegates straight through, so callers can turn caching off via config
// without special-casing the wiring.
func NewQuoteCache(inner marketdata.Provider, ttl time.Duration, opts ...Option) *QuoteCache {
	c := &QuoteCache{
		inner:   inner,
		ttl:     ttl,
		now:     time.Now,
		entries: make(map[string]cachedQuote),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Name delegates to the wrapped provider so health/identity is unaffected.
func (c *QuoteCache) Name() string { return c.inner.Name() }

// Ping delegates to the wrapped provider.
func (c *QuoteCache) Ping(ctx context.Context) error { return c.inner.Ping(ctx) }

// GetQuote returns a cached quote when a fresh entry exists, otherwise fetches
// from the wrapped provider and caches the result.
func (c *QuoteCache) GetQuote(ctx context.Context, t marketdata.Ticker) (marketdata.Quote, error) {
	if c.ttl <= 0 {
		return c.inner.GetQuote(ctx, t)
	}

	key := t.String()
	now := c.now()

	c.mu.Lock()
	if e, ok := c.entries[key]; ok && now.Before(e.expiresAt) {
		c.mu.Unlock()
		return e.quote, nil
	}
	c.mu.Unlock()

	// Cache miss. Fetch outside the lock so a slow upstream call doesn't block
	// cache hits for other symbols. Concurrent misses for the same symbol may
	// both fetch — acceptable for a short-TTL quote cache.
	q, err := c.inner.GetQuote(ctx, t)
	if err != nil {
		return marketdata.Quote{}, err
	}

	c.mu.Lock()
	c.entries[key] = cachedQuote{quote: q, expiresAt: now.Add(c.ttl)}
	c.mu.Unlock()
	return q, nil
}
