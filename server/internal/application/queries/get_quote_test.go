package queries

import (
	"context"
	"errors"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// quoteFake is a provider double that returns a canned quote or error.
type quoteFake struct {
	quote marketdata.Quote
	err   error
}

func (quoteFake) Name() string               { return "fake" }
func (quoteFake) Ping(context.Context) error { return nil }
func (f quoteFake) GetQuote(context.Context, marketdata.Ticker) (marketdata.Quote, error) {
	return f.quote, f.err
}

func TestGetQuoteHandler(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	at := time.Date(2026, 6, 30, 18, 0, 0, 0, time.UTC)
	quote := marketdata.NewQuote(tkr, marketdata.NewMoneyFromFloat(150.25), marketdata.NewMoneyFromFloat(148), 1000, at)

	h := NewGetQuoteHandler(quoteFake{quote: quote})

	got, err := h.Handle(context.Background(), GetQuote{Symbol: "aapl"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if got.Symbol != "AAPL" {
		t.Errorf("Symbol = %q, want AAPL (normalized)", got.Symbol)
	}
	if got.Last != 150.25 {
		t.Errorf("Last = %v, want 150.25", got.Last)
	}
	if got.Change != 2.25 {
		t.Errorf("Change = %v, want 2.25", got.Change)
	}
	if got.Volume != 1000 {
		t.Errorf("Volume = %d, want 1000", got.Volume)
	}
	if got.Time != "2026-06-30T18:00:00Z" {
		t.Errorf("Time = %q", got.Time)
	}
}

func TestGetQuoteHandlerInvalidSymbol(t *testing.T) {
	h := NewGetQuoteHandler(quoteFake{})
	_, err := h.Handle(context.Background(), GetQuote{Symbol: "not a symbol!"})
	if !errors.Is(err, marketdata.ErrInvalidTicker) {
		t.Errorf("err = %v, want ErrInvalidTicker", err)
	}
}

func TestGetQuoteHandlerProviderError(t *testing.T) {
	h := NewGetQuoteHandler(quoteFake{err: marketdata.ErrSymbolNotFound})
	_, err := h.Handle(context.Background(), GetQuote{Symbol: "ZZZZ"})
	if !errors.Is(err, marketdata.ErrSymbolNotFound) {
		t.Errorf("err = %v, want ErrSymbolNotFound", err)
	}
}
