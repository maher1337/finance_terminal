package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// --- fakes -----------------------------------------------------------------

type callRange struct{ start, end time.Time }

// fakeBarProvider records the ranges it was asked for and returns daily bars
// spanning each requested window.
type fakeBarProvider struct {
	calls []callRange
	err   error
}

func (f *fakeBarProvider) GetBars(_ context.Context, _ marketdata.Ticker, _ marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	f.calls = append(f.calls, callRange{start, end})
	if f.err != nil {
		return nil, f.err
	}
	return dailyBars(start, end), nil
}

// fakeBarStore is an in-memory BarStore.
type fakeBarStore struct {
	stored     []marketdata.Bar
	readErr    error
	upsertN    int
	lastUpsert []marketdata.Bar
	readN      int
}

func (s *fakeBarStore) Bars(_ context.Context, _ string, _ marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	s.readN++
	if s.readErr != nil {
		return nil, s.readErr
	}
	var out []marketdata.Bar
	for _, b := range s.stored {
		if !b.Time.Before(start) && b.Time.Before(end) {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *fakeBarStore) UpsertBars(_ context.Context, _ string, _ marketdata.BarInterval, bars []marketdata.Bar) error {
	s.upsertN++
	s.lastUpsert = bars
	s.stored = append(s.stored, bars...)
	return nil
}

func dailyBars(start, end time.Time) []marketdata.Bar {
	var out []marketdata.Bar
	p := marketdata.NewMoneyFromFloat(100)
	for at := start.UTC(); at.Before(end); at = at.Add(24 * time.Hour) {
		out = append(out, marketdata.NewBar(at, p, p, p, p, 1))
	}
	return out
}

func barTicker(t *testing.T) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker("AAPL")
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// Fixed window: 30 daily bars; tail(1d)=5d so cutoff = end-5d.
var (
	winStart = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	winEnd   = time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC)
	winCut   = winEnd.Add(-5 * 24 * time.Hour) // 2026-07-26
)

// --- tests -----------------------------------------------------------------

func TestBarCacheIntradayBypassesStore(t *testing.T) {
	prov := &fakeBarProvider{}
	store := &fakeBarStore{}
	c := NewBarCache(prov, store)

	if _, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval5Min, winStart, winEnd); err != nil {
		t.Fatal(err)
	}
	if store.readN != 0 || store.upsertN != 0 {
		t.Errorf("store touched for intraday: reads=%d upserts=%d, want 0/0", store.readN, store.upsertN)
	}
	if len(prov.calls) != 1 || prov.calls[0].start != winStart || prov.calls[0].end != winEnd {
		t.Errorf("provider calls = %+v, want one full-range call", prov.calls)
	}
}

func TestBarCacheColdMissFetchesFullRangeAndPersists(t *testing.T) {
	prov := &fakeBarProvider{}
	store := &fakeBarStore{} // empty
	c := NewBarCache(prov, store)

	got, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval1Day, winStart, winEnd)
	if err != nil {
		t.Fatal(err)
	}
	if len(prov.calls) != 1 || prov.calls[0].start != winStart || prov.calls[0].end != winEnd {
		t.Errorf("provider calls = %+v, want one full-range fetch", prov.calls)
	}
	if store.upsertN != 1 || len(store.lastUpsert) != 30 {
		t.Errorf("upserts=%d lastUpsert=%d, want 1 upsert of 30 bars", store.upsertN, len(store.lastUpsert))
	}
	if len(got) != 30 {
		t.Errorf("got %d bars, want 30", len(got))
	}
}

func TestBarCacheWarmHitServesStoredPlusFreshTail(t *testing.T) {
	// Pre-populate the closed window [start, cutoff) fully.
	prov := &fakeBarProvider{}
	store := &fakeBarStore{stored: dailyBars(winStart, winCut)} // 25 bars, 07-01..07-25
	c := NewBarCache(prov, store)

	got, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval1Day, winStart, winEnd)
	if err != nil {
		t.Fatal(err)
	}

	// Provider should be hit only for the tail [cutoff, end).
	if len(prov.calls) != 1 || prov.calls[0].start != winCut || prov.calls[0].end != winEnd {
		t.Fatalf("provider calls = %+v, want one tail-only [cutoff,end) call", prov.calls)
	}
	// 25 stored + 5 tail = 30, and the tail was upserted (5 bars).
	if len(got) != 30 {
		t.Errorf("got %d bars, want 30 (25 stored + 5 tail)", len(got))
	}
	if store.upsertN != 1 || len(store.lastUpsert) != 5 {
		t.Errorf("upserts=%d lastUpsert=%d, want 1 upsert of the 5 tail bars", store.upsertN, len(store.lastUpsert))
	}
}

func TestBarCacheIncompleteCoverageBackfills(t *testing.T) {
	// Store has only the recent slice of the closed window, not back to start.
	prov := &fakeBarProvider{}
	store := &fakeBarStore{stored: dailyBars(winCut.Add(-3*24*time.Hour), winCut)} // 07-23..07-25
	c := NewBarCache(prov, store)

	if _, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval1Day, winStart, winEnd); err != nil {
		t.Fatal(err)
	}
	if len(prov.calls) != 1 || prov.calls[0].start != winStart || prov.calls[0].end != winEnd {
		t.Errorf("provider calls = %+v, want a full-range backfill (coverage doesn't reach start)", prov.calls)
	}
}

func TestBarCacheStoreErrorFallsBackToProvider(t *testing.T) {
	prov := &fakeBarProvider{}
	store := &fakeBarStore{readErr: errors.New("db down")}
	c := NewBarCache(prov, store)

	got, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval1Day, winStart, winEnd)
	if err != nil {
		t.Fatalf("expected graceful fallback, got error: %v", err)
	}
	if len(prov.calls) != 1 || prov.calls[0].start != winStart || prov.calls[0].end != winEnd {
		t.Errorf("provider calls = %+v, want one full-range fallback fetch", prov.calls)
	}
	if store.upsertN != 0 {
		t.Errorf("upserts=%d, want 0 when store is down", store.upsertN)
	}
	if len(got) != 30 {
		t.Errorf("got %d bars, want 30", len(got))
	}
}

func TestBarCachePropagatesProviderError(t *testing.T) {
	prov := &fakeBarProvider{err: marketdata.ErrSymbolNotFound}
	store := &fakeBarStore{}
	c := NewBarCache(prov, store)

	if _, err := c.GetBars(context.Background(), barTicker(t), marketdata.Interval1Day, winStart, winEnd); !errors.Is(err, marketdata.ErrSymbolNotFound) {
		t.Errorf("err = %v, want ErrSymbolNotFound", err)
	}
}
