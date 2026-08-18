package cache

import (
	"context"
	"sync"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// FundamentalsCache decorates a valuation.FundamentalsProvider with a
// per-symbol TTL cache. Fundamentals change on a reporting cadence, not
// tick-by-tick, so a long TTL keeps us far under vendor rate limits while the
// figures stay effectively current. Only successful lookups are cached —
// errors always pass through so a transient failure is never sticky.
type FundamentalsCache struct {
	inner valuation.FundamentalsProvider
	ttl   time.Duration
	now   func() time.Time

	mu      sync.Mutex
	entries map[string]cachedFundamentals
}

type cachedFundamentals struct {
	fundamentals valuation.Fundamentals
	expiresAt    time.Time
}

// compile-time assertion that the cache satisfies the domain port it wraps.
var _ valuation.FundamentalsProvider = (*FundamentalsCache)(nil)

// FundamentalsOption configures a FundamentalsCache.
type FundamentalsOption func(*FundamentalsCache)

// WithFundamentalsClock overrides the time source (used in tests).
func WithFundamentalsClock(now func() time.Time) FundamentalsOption {
	return func(c *FundamentalsCache) { c.now = now }
}

// NewFundamentalsCache wraps inner with a TTL cache. A ttl <= 0 disables
// caching: every call delegates straight through, so callers can turn caching
// off via config without special-casing the wiring.
func NewFundamentalsCache(inner valuation.FundamentalsProvider, ttl time.Duration, opts ...FundamentalsOption) *FundamentalsCache {
	c := &FundamentalsCache{
		inner:   inner,
		ttl:     ttl,
		now:     time.Now,
		entries: make(map[string]cachedFundamentals),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Name delegates to the wrapped provider so source identity is unaffected.
func (c *FundamentalsCache) Name() string { return c.inner.Name() }

// GetFundamentals returns a cached snapshot when a fresh entry exists,
// otherwise fetches from the wrapped provider and caches the result.
func (c *FundamentalsCache) GetFundamentals(ctx context.Context, t marketdata.Ticker) (valuation.Fundamentals, error) {
	if c.ttl <= 0 {
		return c.inner.GetFundamentals(ctx, t)
	}

	key := t.String()
	now := c.now()

	c.mu.Lock()
	if e, ok := c.entries[key]; ok && now.Before(e.expiresAt) {
		c.mu.Unlock()
		return e.fundamentals, nil
	}
	c.mu.Unlock()

	// Cache miss. Fetch outside the lock so a slow upstream call doesn't block
	// cache hits for other symbols. Concurrent misses for the same symbol may
	// both fetch — acceptable for this cache.
	f, err := c.inner.GetFundamentals(ctx, t)
	if err != nil {
		return valuation.Fundamentals{}, err
	}

	c.mu.Lock()
	c.entries[key] = cachedFundamentals{fundamentals: f, expiresAt: now.Add(c.ttl)}
	c.mu.Unlock()
	return f, nil
}
