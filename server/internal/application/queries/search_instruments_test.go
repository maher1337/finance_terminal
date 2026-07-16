package queries

import (
	"context"
	"errors"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
)

// searchFake is an InstrumentSearcher double that records the args it was called
// with and returns canned results or an error.
type searchFake struct {
	results   []marketdata.Instrument
	err       error
	gotQuery  string
	gotLimit  int
	callCount int
}

func (f *searchFake) SearchInstruments(_ context.Context, query string, limit int) ([]marketdata.Instrument, error) {
	f.callCount++
	f.gotQuery = query
	f.gotLimit = limit
	return f.results, f.err
}

func instrument(t *testing.T, symbol, name, exchange string) marketdata.Instrument {
	t.Helper()
	tk, err := marketdata.NewTicker(symbol)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", symbol, err)
	}
	return marketdata.NewInstrument(tk, name, exchange)
}

func TestSearchInstrumentsHandler(t *testing.T) {
	fake := &searchFake{results: []marketdata.Instrument{
		instrument(t, "AAPL", "Apple Inc.", "NASDAQ"),
		instrument(t, "AAPB", "GraniteShares 2x Long AAPL", "NASDAQ"),
	}}
	h := NewSearchInstrumentsHandler(fake)

	got, err := h.Handle(context.Background(), SearchInstruments{Query: "  aapl ", Limit: 5})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if fake.gotQuery != "aapl" {
		t.Errorf("searcher query = %q, want trimmed %q", fake.gotQuery, "aapl")
	}
	if fake.gotLimit != 5 {
		t.Errorf("searcher limit = %d, want 5", fake.gotLimit)
	}
	if len(got) != 2 {
		t.Fatalf("got %d results, want 2", len(got))
	}
	if got[0] != (InstrumentResult{Symbol: "AAPL", Name: "Apple Inc.", Exchange: "NASDAQ"}) {
		t.Errorf("got[0] = %+v", got[0])
	}
}

func TestSearchInstrumentsHandlerBlankQuery(t *testing.T) {
	fake := &searchFake{}
	h := NewSearchInstrumentsHandler(fake)

	got, err := h.Handle(context.Background(), SearchInstruments{Query: "   "})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d results, want 0 for blank query", len(got))
	}
	if fake.callCount != 0 {
		t.Errorf("searcher called %d times, want 0 for blank query", fake.callCount)
	}
}

func TestSearchInstrumentsHandlerLimitClamping(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{"zero uses default", 0, DefaultSearchLimit},
		{"negative uses default", -3, DefaultSearchLimit},
		{"over max is capped", MaxSearchLimit + 100, MaxSearchLimit},
		{"in range is kept", 7, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &searchFake{}
			h := NewSearchInstrumentsHandler(fake)
			if _, err := h.Handle(context.Background(), SearchInstruments{Query: "x", Limit: tt.in}); err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if fake.gotLimit != tt.want {
				t.Errorf("limit = %d, want %d", fake.gotLimit, tt.want)
			}
		})
	}
}

func TestSearchInstrumentsHandlerError(t *testing.T) {
	fake := &searchFake{err: errors.New("provider down")}
	h := NewSearchInstrumentsHandler(fake)
	if _, err := h.Handle(context.Background(), SearchInstruments{Query: "aapl"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}
