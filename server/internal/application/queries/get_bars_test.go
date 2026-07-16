package queries

import (
	"context"
	"errors"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// barsFake records the args it was called with and returns canned bars/error.
type barsFake struct {
	gotInterval marketdata.BarInterval
	gotStart    time.Time
	gotEnd      time.Time
	returnBars  []marketdata.Bar
	err         error
	callCount   int
}

func (f *barsFake) GetBars(_ context.Context, _ marketdata.Ticker, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	f.callCount++
	f.gotInterval = interval
	f.gotStart = start
	f.gotEnd = end
	return f.returnBars, f.err
}

func TestGetBarsHandler(t *testing.T) {
	at := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	fake := &barsFake{returnBars: []marketdata.Bar{
		marketdata.NewBar(at, marketdata.NewMoneyFromFloat(100), marketdata.NewMoneyFromFloat(102),
			marketdata.NewMoneyFromFloat(99), marketdata.NewMoneyFromFloat(101), 1000),
	}}
	h := NewGetBarsHandler(fake)

	got, err := h.Handle(context.Background(), GetBars{Symbol: "aapl", Range: "1m"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}

	if got.Symbol != "AAPL" {
		t.Errorf("Symbol = %q, want AAPL", got.Symbol)
	}
	if got.Range != "1M" {
		t.Errorf("Range = %q, want normalized 1M", got.Range)
	}
	if got.Interval != "1d" {
		t.Errorf("Interval = %q, want 1d for 1M", got.Interval)
	}
	if len(got.Bars) != 1 {
		t.Fatalf("got %d bars, want 1", len(got.Bars))
	}
	if got.Bars[0] != (BarDTO{Time: "2026-07-01T00:00:00Z", Open: 100, High: 102, Low: 99, Close: 101, Volume: 1000}) {
		t.Errorf("bar DTO = %+v", got.Bars[0])
	}
	if fake.gotInterval != marketdata.Interval1Day {
		t.Errorf("provider interval = %q, want 1d", fake.gotInterval)
	}
	// 1M preset looks back 31 days.
	if window := fake.gotEnd.Sub(fake.gotStart); window != 31*24*time.Hour {
		t.Errorf("window = %v, want 31d", window)
	}
}

func TestGetBarsHandlerRangeToInterval(t *testing.T) {
	tests := []struct {
		rng          string
		wantInterval marketdata.BarInterval
		wantLookback time.Duration
	}{
		{"1D", marketdata.Interval5Min, 24 * time.Hour},
		{"5D", marketdata.Interval30Min, 5 * 24 * time.Hour},
		{"6M", marketdata.Interval1Day, 183 * 24 * time.Hour},
		{"1Y", marketdata.Interval1Day, 365 * 24 * time.Hour},
		{"5Y", marketdata.Interval1Week, 5 * 365 * 24 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.rng, func(t *testing.T) {
			fake := &barsFake{}
			h := NewGetBarsHandler(fake)
			if _, err := h.Handle(context.Background(), GetBars{Symbol: "AAPL", Range: tt.rng}); err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if fake.gotInterval != tt.wantInterval {
				t.Errorf("interval = %q, want %q", fake.gotInterval, tt.wantInterval)
			}
			if w := fake.gotEnd.Sub(fake.gotStart); w != tt.wantLookback {
				t.Errorf("lookback = %v, want %v", w, tt.wantLookback)
			}
		})
	}
}

func TestGetBarsHandlerInvalidRange(t *testing.T) {
	fake := &barsFake{}
	h := NewGetBarsHandler(fake)
	_, err := h.Handle(context.Background(), GetBars{Symbol: "AAPL", Range: "10Y"})
	if !errors.Is(err, ErrInvalidRange) {
		t.Errorf("err = %v, want ErrInvalidRange", err)
	}
	if fake.callCount != 0 {
		t.Errorf("provider called %d times, want 0 for invalid range", fake.callCount)
	}
}

func TestGetBarsHandlerInvalidSymbol(t *testing.T) {
	h := NewGetBarsHandler(&barsFake{})
	_, err := h.Handle(context.Background(), GetBars{Symbol: "not valid!", Range: "1M"})
	if !errors.Is(err, marketdata.ErrInvalidTicker) {
		t.Errorf("err = %v, want ErrInvalidTicker", err)
	}
}

func TestGetBarsHandlerProviderError(t *testing.T) {
	fake := &barsFake{err: marketdata.ErrSymbolNotFound}
	h := NewGetBarsHandler(fake)
	_, err := h.Handle(context.Background(), GetBars{Symbol: "ZZZZ", Range: "1M"})
	if !errors.Is(err, marketdata.ErrSymbolNotFound) {
		t.Errorf("err = %v, want ErrSymbolNotFound", err)
	}
}
