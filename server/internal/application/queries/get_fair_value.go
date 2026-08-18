package queries

import (
	"context"
	"fmt"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// GetFairValue asks for a fair-value assessment of a symbol: every applicable
// valuation model's estimate, the blended range, and a verdict against the
// latest traded price.
type GetFairValue struct {
	Symbol string
}

// FairValueModel is one model's estimate in the read model, with its upside
// versus the last traded price.
type FairValueModel struct {
	Model         string  `json:"model"` // valuation.Model token
	FairValue     float64 `json:"fairValue"`
	UpsidePercent float64 `json:"upsidePercent"` // (fairValue - last) / last * 100
}

// FairValueInputs echoes the fundamentals the models consumed, so the UI can
// show every estimate's inputs. Zero means the vendor had no usable figure.
type FairValueInputs struct {
	EPS                  float64 `json:"eps"`
	BookValuePerShare    float64 `json:"bookValuePerShare"`
	FreeCashFlowPerShare float64 `json:"freeCashFlowPerShare"`
	EPSGrowth5Y          float64 `json:"epsGrowth5y"` // percent per year
}

// FairValueAssumptions echoes the fixed model assumptions.
type FairValueAssumptions struct {
	DiscountRate   float64 `json:"discountRate"`   // DCF, e.g. 0.09
	TerminalGrowth float64 `json:"terminalGrowth"` // DCF, e.g. 0.025
	HorizonYears   int     `json:"horizonYears"`   // DCF projection horizon
}

// FairValueResult is the read model returned to the UI.
type FairValueResult struct {
	Symbol      string               `json:"symbol"`
	Last        float64              `json:"last"`
	Models      []FairValueModel     `json:"models"`
	RangeLow    float64              `json:"rangeLow"`
	RangeMid    float64              `json:"rangeMid"`
	RangeHigh   float64              `json:"rangeHigh"`
	Verdict     string               `json:"verdict"` // valuation.Verdict token
	Inputs      FairValueInputs      `json:"inputs"`
	Assumptions FairValueAssumptions `json:"assumptions"`
	AsOf        string               `json:"asOf"`   // RFC3339; empty when unknown
	Source      string               `json:"source"` // fundamentals vendor, e.g. "finnhub"; "stub" = synthetic
}

// GetFairValueHandler implements application.QueryHandler[GetFairValue, FairValueResult].
type GetFairValueHandler struct {
	fundamentals valuation.FundamentalsProvider
	quotes       marketdata.Provider
}

// NewGetFairValueHandler wires the handler with the fundamentals and quote ports.
func NewGetFairValueHandler(f valuation.FundamentalsProvider, q marketdata.Provider) GetFairValueHandler {
	return GetFairValueHandler{fundamentals: f, quotes: q}
}

// Handle validates the symbol, loads fundamentals and the latest quote via
// their ports, runs the domain valuation, and maps the outcome to a read model.
func (h GetFairValueHandler) Handle(ctx context.Context, q GetFairValue) (FairValueResult, error) {
	ticker, err := marketdata.NewTicker(q.Symbol)
	if err != nil {
		return FairValueResult{}, fmt.Errorf("get fair value: %w", err)
	}

	fund, err := h.fundamentals.GetFundamentals(ctx, ticker)
	if err != nil {
		return FairValueResult{}, fmt.Errorf("get fair value %s: fundamentals: %w", ticker, err)
	}

	quote, err := h.quotes.GetQuote(ctx, ticker)
	if err != nil {
		return FairValueResult{}, fmt.Errorf("get fair value %s: quote: %w", ticker, err)
	}

	result, err := valuation.Assess(fund)
	if err != nil {
		return FairValueResult{}, fmt.Errorf("get fair value %s: %w", ticker, err)
	}

	last := quote.Last
	models := make([]FairValueModel, len(result.Estimates))
	for i, e := range result.Estimates {
		m := FairValueModel{Model: string(e.Model), FairValue: e.FairValue.Float64()}
		if !last.IsZero() {
			m.UpsidePercent = (e.FairValue.Float64() - last.Float64()) / last.Float64() * 100
		}
		models[i] = m
	}

	asOf := ""
	if !result.AsOf.IsZero() {
		asOf = result.AsOf.Format("2006-01-02T15:04:05Z07:00")
	}

	return FairValueResult{
		Symbol:    ticker.String(),
		Last:      last.Float64(),
		Models:    models,
		RangeLow:  result.Low.Float64(),
		RangeMid:  result.Mid.Float64(),
		RangeHigh: result.High.Float64(),
		Verdict:   string(result.Verdict(last)),
		Inputs: FairValueInputs{
			EPS:                  fund.EPS.Float64(),
			BookValuePerShare:    fund.BookValuePerShare.Float64(),
			FreeCashFlowPerShare: fund.FreeCashFlowPerShare.Float64(),
			EPSGrowth5Y:          fund.EPSGrowth5Y,
		},
		Assumptions: FairValueAssumptions{
			DiscountRate:   valuation.DCFDiscountRate,
			TerminalGrowth: valuation.DCFTerminalGrowth,
			HorizonYears:   valuation.DCFHorizonYears,
		},
		AsOf:   asOf,
		Source: h.fundamentals.Name(),
	}, nil
}
