package cache

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// countingProvider is a Provider double that counts GetQuote calls and can be
// told to fail, so the cache's fetch/hit/error behavior can be observed.
type countingProvider struct {
	mu    sync.Mutex
	calls int
	last  float64
	err   error
}

func (p *countingProvider) Name() string               { return "counting" }
func (p *countingProvider) Ping(context.Context) error { return nil }
func (p *countingProvider) GetQuote(_ context.Context, t marketdata.Ticker) (marketdata.Quote, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.err != nil {
		return marketdata.Quote{}, p.err
	}
	last := marketdata.NewMoneyFromFloat(p.last)
	return marketdata.NewQuote(t, last, marketdata.NewMoneyFromFloat(0), 0, time.Unix(0, 0).UTC()), nil
}

func ticker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", s, err)
	}
	return tk
}

func TestQuoteCacheHitsWithinTTL(t *testing.T) {
	inner := &countingProvider{last: 100}
	now := time.Unix(1000, 0)
	c := NewQuoteCache(inner, 5*time.Second, WithClock(func() time.Time { return now }))

	tk := ticker(t, "AAPL")
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := c.GetQuote(ctx, tk); err != nil {
			t.Fatalf("GetQuote #%d: %v", i, err)
		}
	}
	if inner.calls != 1 {
		t.Errorf("inner called %d times, want 1 (cached within TTL)", inner.calls)
	}
}

func TestQuoteCacheRefetchesAfterExpiry(t *testing.T) {
	inner := &countingProvider{last: 100}
	now := time.Unix(1000, 0)
	c := NewQuoteCache(inner, 5*time.Second, WithClock(func() time.Time { return now }))

	tk := ticker(t, "AAPL")
	ctx := context.Background()

	if _, err := c.GetQuote(ctx, tk); err != nil {
		t.Fatal(err)
	}
	now = now.Add(6 * time.Second) // past the TTL
	if _, err := c.GetQuote(ctx, tk); err != nil {
		t.Fatal(err)
	}
	if inner.calls != 2 {
		t.Errorf("inner called %d times, want 2 (entry expired)", inner.calls)
	}
}

func TestQuoteCacheKeysBySymbol(t *testing.T) {
	inner := &countingProvider{last: 100}
	now := time.Unix(1000, 0)
	c := NewQuoteCache(inner, time.Minute, WithClock(func() time.Time { return now }))
	ctx := context.Background()

	_, _ = c.GetQuote(ctx, ticker(t, "AAPL"))
	_, _ = c.GetQuote(ctx, ticker(t, "MSFT"))
	_, _ = c.GetQuote(ctx, ticker(t, "AAPL")) // cached

	if inner.calls != 2 {
		t.Errorf("inner called %d times, want 2 (one per distinct symbol)", inner.calls)
	}
}

func TestQuoteCacheDoesNotCacheErrors(t *testing.T) {
	inner := &countingProvider{err: marketdata.ErrRateLimited}
	now := time.Unix(1000, 0)
	c := NewQuoteCache(inner, time.Minute, WithClock(func() time.Time { return now }))
	tk := ticker(t, "AAPL")
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		if _, err := c.GetQuote(ctx, tk); !errors.Is(err, marketdata.ErrRateLimited) {
			t.Fatalf("err = %v, want ErrRateLimited", err)
		}
	}
	if inner.calls != 2 {
		t.Errorf("inner called %d times, want 2 (errors are not cached)", inner.calls)
	}
}

func TestQuoteCacheDisabledWhenTTLZero(t *testing.T) {
	inner := &countingProvider{last: 100}
	c := NewQuoteCache(inner, 0)
	tk := ticker(t, "AAPL")
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := c.GetQuote(ctx, tk); err != nil {
			t.Fatal(err)
		}
	}
	if inner.calls != 3 {
		t.Errorf("inner called %d times, want 3 (caching disabled)", inner.calls)
	}
}

func TestQuoteCacheDelegatesNameAndPing(t *testing.T) {
	c := NewQuoteCache(&countingProvider{}, time.Minute)
	if c.Name() != "counting" {
		t.Errorf("Name() = %q, want delegated %q", c.Name(), "counting")
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Errorf("Ping() = %v, want nil", err)
	}
}
