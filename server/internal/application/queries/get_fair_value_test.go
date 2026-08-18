package queries

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// fundamentalsFake is a FundamentalsProvider double returning canned data.
type fundamentalsFake struct {
	fundamentals valuation.Fundamentals
	err          error
}

func (fundamentalsFake) Name() string { return "fake-fundamentals" }
func (f fundamentalsFake) GetFundamentals(context.Context, marketdata.Ticker) (valuation.Fundamentals, error) {
	return f.fundamentals, f.err
}

func TestGetFairValueHandler(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	asOf := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	fund := valuation.Fundamentals{
		Ticker:               tkr,
		EPS:                  marketdata.NewMoneyFromFloat(6),
		BookValuePerShare:    marketdata.NewMoneyFromFloat(4),
		FreeCashFlowPerShare: marketdata.NewMoneyFromFloat(7),
		EPSGrowth5Y:          8,
		AsOf:                 asOf,
	}
	quote := marketdata.NewQuote(tkr,
		marketdata.NewMoneyFromFloat(100), marketdata.NewMoneyFromFloat(99), 1000, asOf)

	h := NewGetFairValueHandler(fundamentalsFake{fundamentals: fund}, quoteFake{quote: quote})

	got, err := h.Handle(context.Background(), GetFairValue{Symbol: "aapl"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if got.Symbol != "AAPL" {
		t.Errorf("Symbol = %q, want AAPL (normalized)", got.Symbol)
	}
	if got.Last != 100 {
		t.Errorf("Last = %v, want 100", got.Last)
	}
	if len(got.Models) != 3 {
		t.Fatalf("models = %d, want 3", len(got.Models))
	}
	// pe_multiple: 6 × (8.5 + 2×8) = 147, upside vs 100 = +47%.
	var pe *FairValueModel
	for i := range got.Models {
		if got.Models[i].Model == string(valuation.ModelPEMultiple) {
			pe = &got.Models[i]
		}
	}
	if pe == nil {
		t.Fatalf("pe_multiple missing from %v", got.Models)
	}
	if math.Abs(pe.FairValue-147) > 0.01 {
		t.Errorf("pe fairValue = %v, want 147", pe.FairValue)
	}
	if math.Abs(pe.UpsidePercent-47) > 0.01 {
		t.Errorf("pe upside = %v, want 47", pe.UpsidePercent)
	}
	if got.RangeLow > got.RangeMid || got.RangeMid > got.RangeHigh {
		t.Errorf("range not ordered: %v <= %v <= %v", got.RangeLow, got.RangeMid, got.RangeHigh)
	}
	if got.Verdict == "" {
		t.Error("Verdict is empty")
	}
	if got.Inputs.EPS != 6 || got.Inputs.EPSGrowth5Y != 8 {
		t.Errorf("Inputs = %+v", got.Inputs)
	}
	if got.Assumptions.HorizonYears != valuation.DCFHorizonYears {
		t.Errorf("HorizonYears = %d", got.Assumptions.HorizonYears)
	}
	if got.AsOf != "2026-08-01T00:00:00Z" {
		t.Errorf("AsOf = %q", got.AsOf)
	}
	if got.Source != "fake-fundamentals" {
		t.Errorf("Source = %q, want fake-fundamentals", got.Source)
	}
}

func TestGetFairValueHandlerInvalidSymbol(t *testing.T) {
	h := NewGetFairValueHandler(fundamentalsFake{}, quoteFake{})
	_, err := h.Handle(context.Background(), GetFairValue{Symbol: "not a symbol!"})
	if !errors.Is(err, marketdata.ErrInvalidTicker) {
		t.Errorf("err = %v, want ErrInvalidTicker", err)
	}
}

func TestGetFairValueHandlerErrors(t *testing.T) {
	fund := valuation.Fundamentals{EPS: marketdata.NewMoneyFromFloat(5)}
	tests := []struct {
		name    string
		f       fundamentalsFake
		q       quoteFake
		wantErr error
	}{
		{
			name:    "fundamentals provider fails",
			f:       fundamentalsFake{err: marketdata.ErrSymbolNotFound},
			wantErr: marketdata.ErrSymbolNotFound,
		},
		{
			name:    "quote provider fails",
			f:       fundamentalsFake{fundamentals: fund},
			q:       quoteFake{err: marketdata.ErrRateLimited},
			wantErr: marketdata.ErrRateLimited,
		},
		{
			name:    "no model applies",
			f:       fundamentalsFake{fundamentals: valuation.Fundamentals{}},
			wantErr: valuation.ErrInsufficientData,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewGetFairValueHandler(tc.f, tc.q)
			_, err := h.Handle(context.Background(), GetFairValue{Symbol: "AAPL"})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
