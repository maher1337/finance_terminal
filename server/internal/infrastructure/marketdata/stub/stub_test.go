package stub

import (
	"context"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

func TestStubProvider(t *testing.T) {
	p := New()

	if got := p.Name(); got != "stub" {
		t.Errorf("Name() = %q, want %q", got, "stub")
	}
	if err := p.Ping(context.Background()); err != nil {
		t.Errorf("Ping() error = %v, want nil", err)
	}
}

func TestStubGetQuote(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	q, err := New().GetQuote(context.Background(), tkr)
	if err != nil {
		t.Fatalf("GetQuote() error = %v", err)
	}
	if q.Ticker != tkr {
		t.Errorf("Ticker = %v, want %v", q.Ticker, tkr)
	}
	if q.Change.String() != "1.00" {
		t.Errorf("Change = %q, want %q", q.Change.String(), "1.00")
	}
}

func TestStubGetFundamentals(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	p := New()

	f, err := p.GetFundamentals(context.Background(), tkr)
	if err != nil {
		t.Fatalf("GetFundamentals() error = %v", err)
	}
	if f.Ticker != tkr {
		t.Errorf("Ticker = %v, want %v", f.Ticker, tkr)
	}
	// Every figure must be positive so all valuation models apply in dev.
	if f.EPS.Float64() <= 0 || f.BookValuePerShare.Float64() <= 0 ||
		f.FreeCashFlowPerShare.Float64() <= 0 || f.EPSGrowth5Y <= 0 {
		t.Errorf("fundamentals must be positive, got %+v", f)
	}

	// Deterministic: the same ticker always yields the same figures.
	again, err := p.GetFundamentals(context.Background(), tkr)
	if err != nil {
		t.Fatalf("GetFundamentals() error = %v", err)
	}
	if again != f {
		t.Errorf("fundamentals not deterministic: %+v vs %+v", again, f)
	}
}

func TestStubSearchInstruments(t *testing.T) {
	p := New()
	ctx := context.Background()

	t.Run("exact symbol ranks first", func(t *testing.T) {
		got, err := p.SearchInstruments(ctx, "aapl", 10)
		if err != nil {
			t.Fatalf("SearchInstruments: %v", err)
		}
		if len(got) == 0 || got[0].Ticker().String() != "AAPL" {
			t.Fatalf("want AAPL first, got %+v", got)
		}
	})

	t.Run("matches company name case-insensitively", func(t *testing.T) {
		got, err := p.SearchInstruments(ctx, "microsoft", 10)
		if err != nil {
			t.Fatalf("SearchInstruments: %v", err)
		}
		if len(got) != 1 || got[0].Ticker().String() != "MSFT" {
			t.Fatalf("want [MSFT], got %+v", got)
		}
	})

	t.Run("respects limit", func(t *testing.T) {
		// "A" prefixes AAPL, AMZN; substring in others via name — cap at 1.
		got, err := p.SearchInstruments(ctx, "a", 1)
		if err != nil {
			t.Fatalf("SearchInstruments: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("want 1 result, got %d", len(got))
		}
	})

	t.Run("blank query yields nothing", func(t *testing.T) {
		got, err := p.SearchInstruments(ctx, "   ", 10)
		if err != nil {
			t.Fatalf("SearchInstruments: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("want 0 results, got %d", len(got))
		}
	})
}

func TestStubGetBars(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC) // 5 daily steps

	bars, err := New().GetBars(context.Background(), tkr, marketdata.Interval1Day, start, end)
	if err != nil {
		t.Fatalf("GetBars: %v", err)
	}

	if len(bars) != 5 {
		t.Fatalf("got %d bars, want 5 daily bars over [start,end)", len(bars))
	}
	if !bars[0].Time.Equal(start) {
		t.Errorf("first bar at %v, want %v", bars[0].Time, start)
	}
	// Ascending, 1-day apart, and each candle is internally consistent.
	for i, b := range bars {
		if b.High.Float64() < b.Low.Float64() {
			t.Errorf("bar[%d] high %s < low %s", i, b.High, b.Low)
		}
		if i > 0 && !b.Time.After(bars[i-1].Time) {
			t.Errorf("bar[%d] time not ascending: %v", i, b.Time)
		}
	}

	// Deterministic: same inputs -> identical series.
	again, _ := New().GetBars(context.Background(), tkr, marketdata.Interval1Day, start, end)
	if bars[2] != again[2] {
		t.Errorf("series is not deterministic: %+v vs %+v", bars[2], again[2])
	}
}
