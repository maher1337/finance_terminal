package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// countingFundamentals counts upstream calls and returns a canned result.
type countingFundamentals struct {
	calls int
	f     valuation.Fundamentals
	err   error
}

func (*countingFundamentals) Name() string { return "counting" }
func (c *countingFundamentals) GetFundamentals(context.Context, marketdata.Ticker) (valuation.Fundamentals, error) {
	c.calls++
	return c.f, c.err
}

func TestFundamentalsCacheNameDelegates(t *testing.T) {
	c := NewFundamentalsCache(&countingFundamentals{}, time.Hour)
	if got := c.Name(); got != "counting" {
		t.Errorf("Name() = %q, want counting (delegated)", got)
	}
}

func fundamentalsFor(t *testing.T, symbol string, eps float64) (marketdata.Ticker, valuation.Fundamentals) {
	t.Helper()
	tk, err := marketdata.NewTicker(symbol)
	if err != nil {
		t.Fatalf("NewTicker: %v", err)
	}
	return tk, valuation.Fundamentals{Ticker: tk, EPS: marketdata.NewMoneyFromFloat(eps)}
}

func TestFundamentalsCacheServesFreshEntry(t *testing.T) {
	tk, f := fundamentalsFor(t, "AAPL", 6)
	inner := &countingFundamentals{f: f}
	now := time.Unix(1000, 0)
	c := NewFundamentalsCache(inner, time.Hour, WithFundamentalsClock(func() time.Time { return now }))

	for i := 0; i < 3; i++ {
		got, err := c.GetFundamentals(context.Background(), tk)
		if err != nil {
			t.Fatalf("GetFundamentals: %v", err)
		}
		if got.EPS.Float64() != 6 {
			t.Errorf("EPS = %v, want 6", got.EPS.Float64())
		}
	}
	if inner.calls != 1 {
		t.Errorf("upstream calls = %d, want 1 (cached)", inner.calls)
	}
}

func TestFundamentalsCacheExpires(t *testing.T) {
	tk, f := fundamentalsFor(t, "AAPL", 6)
	inner := &countingFundamentals{f: f}
	now := time.Unix(1000, 0)
	c := NewFundamentalsCache(inner, time.Hour, WithFundamentalsClock(func() time.Time { return now }))

	if _, err := c.GetFundamentals(context.Background(), tk); err != nil {
		t.Fatalf("GetFundamentals: %v", err)
	}
	now = now.Add(2 * time.Hour)
	if _, err := c.GetFundamentals(context.Background(), tk); err != nil {
		t.Fatalf("GetFundamentals: %v", err)
	}
	if inner.calls != 2 {
		t.Errorf("upstream calls = %d, want 2 (expired entry refetched)", inner.calls)
	}
}

func TestFundamentalsCacheDoesNotCacheErrors(t *testing.T) {
	tk, _ := fundamentalsFor(t, "AAPL", 6)
	inner := &countingFundamentals{err: errors.New("boom")}
	c := NewFundamentalsCache(inner, time.Hour)

	for i := 0; i < 2; i++ {
		if _, err := c.GetFundamentals(context.Background(), tk); err == nil {
			t.Fatal("expected error")
		}
	}
	if inner.calls != 2 {
		t.Errorf("upstream calls = %d, want 2 (errors pass through)", inner.calls)
	}
}

func TestFundamentalsCacheDisabledTTL(t *testing.T) {
	tk, f := fundamentalsFor(t, "AAPL", 6)
	inner := &countingFundamentals{f: f}
	c := NewFundamentalsCache(inner, 0)

	for i := 0; i < 2; i++ {
		if _, err := c.GetFundamentals(context.Background(), tk); err != nil {
			t.Fatalf("GetFundamentals: %v", err)
		}
	}
	if inner.calls != 2 {
		t.Errorf("upstream calls = %d, want 2 (caching disabled)", inner.calls)
	}
}
