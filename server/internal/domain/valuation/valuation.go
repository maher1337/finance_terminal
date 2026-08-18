// Package valuation is the domain for intrinsic-value estimation: the
// fundamentals value object, the fair-value models, and the port an external
// fundamentals vendor implements. Like every domain package it is pure Go — no
// I/O, no framework imports — and depends only on sibling domain packages.
package valuation

import (
	"context"
	"errors"
	"math"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// ErrInsufficientData is returned when the available fundamentals support none
// of the valuation models (e.g. negative earnings and no cash-flow data).
var ErrInsufficientData = errors.New("valuation: insufficient fundamentals to estimate fair value")

// Fundamentals is a point-in-time snapshot of the per-share figures the models
// consume. Per-share amounts are Money; a zero (or negative) value means the
// vendor had no usable figure and any model needing it is skipped.
type Fundamentals struct {
	Ticker               marketdata.Ticker
	EPS                  marketdata.Money // diluted earnings per share, trailing twelve months
	BookValuePerShare    marketdata.Money // shareholder equity per share, most recent
	FreeCashFlowPerShare marketdata.Money // free cash flow per share, trailing twelve months
	EPSGrowth5Y          float64          // estimated annual EPS growth, percent (e.g. 8.1)
	AsOf                 time.Time        // when the vendor reported the figures
}

// FundamentalsProvider is the port for an external fundamentals vendor.
// Concrete adapters live in infrastructure/marketdata (one package per vendor).
// Adapters return marketdata.ErrSymbolNotFound / ErrRateLimited like the other
// market-data ports.
type FundamentalsProvider interface {
	// Name identifies the underlying vendor (e.g. "finnhub", "stub"). It is
	// surfaced in read models so synthetic data can never masquerade as real.
	Name() string
	// GetFundamentals returns the latest fundamentals snapshot for a ticker.
	GetFundamentals(ctx context.Context, t marketdata.Ticker) (Fundamentals, error)
}

// Model identifies a valuation model. The string values are stable API tokens
// used in read models.
type Model string

const (
	// ModelGraham is the Graham number: √(22.5 × EPS × book value per share) —
	// an asset-and-earnings anchored ceiling for a defensive investor.
	ModelGraham Model = "graham"
	// ModelPEMultiple is Graham's growth formula: EPS × (8.5 + 2g), a fair
	// earnings multiple scaled by expected growth (g in percent).
	ModelPEMultiple Model = "pe_multiple"
	// ModelDCF discounts projected free cash flow per share over a fixed
	// horizon plus a terminal value.
	ModelDCF Model = "dcf"
)

// Model assumptions. Exported so read models can surface them to the UI —
// every estimate should show its inputs, nothing is a black box.
const (
	// GrahamMultiplier is the 22.5 in the Graham number (a max P/E of 15 times
	// a max P/B of 1.5).
	GrahamMultiplier = 22.5
	// BaseFairPE is the no-growth fair multiple in Graham's growth formula.
	BaseFairPE = 8.5
	// MinFairPE / MaxFairPE clamp the growth-scaled multiple to a sane band.
	MinFairPE = 5.0
	MaxFairPE = 35.0
	// MaxGrowthPercent caps the vendor growth estimate fed into the models, so
	// one optimistic figure cannot run away with the valuation.
	MaxGrowthPercent = 20.0
	// DCFHorizonYears is the explicit projection horizon.
	DCFHorizonYears = 5
	// DCFDiscountRate is the annual rate future cash flows are discounted at.
	DCFDiscountRate = 0.09
	// DCFTerminalGrowth is the perpetual growth rate applied after the horizon.
	DCFTerminalGrowth = 0.025
)

// Estimate is one model's fair-value output.
type Estimate struct {
	Model     Model
	FairValue marketdata.Money
}

// Result is the outcome of assessing an instrument: every applicable model's
// estimate plus the blended range across them.
type Result struct {
	Ticker    marketdata.Ticker
	Estimates []Estimate
	Low       marketdata.Money // lowest model estimate
	Mid       marketdata.Money // mean of the model estimates
	High      marketdata.Money // highest model estimate
	AsOf      time.Time
}

// Assess runs every valuation model the fundamentals can support and blends
// them into a fair-value range. Models with missing or non-positive inputs are
// skipped; if none apply it returns ErrInsufficientData.
func Assess(f Fundamentals) (Result, error) {
	growth := clamp(f.EPSGrowth5Y, 0, MaxGrowthPercent)

	var estimates []Estimate
	if v, ok := grahamNumber(f.EPS, f.BookValuePerShare); ok {
		estimates = append(estimates, Estimate{Model: ModelGraham, FairValue: v})
	}
	if v, ok := peMultiple(f.EPS, growth); ok {
		estimates = append(estimates, Estimate{Model: ModelPEMultiple, FairValue: v})
	}
	if v, ok := dcf(f.FreeCashFlowPerShare, growth); ok {
		estimates = append(estimates, Estimate{Model: ModelDCF, FairValue: v})
	}
	if len(estimates) == 0 {
		return Result{}, ErrInsufficientData
	}

	low, high, sum := estimates[0].FairValue, estimates[0].FairValue, 0.0
	for _, e := range estimates {
		if e.FairValue.E4() < low.E4() {
			low = e.FairValue
		}
		if e.FairValue.E4() > high.E4() {
			high = e.FairValue
		}
		sum += e.FairValue.Float64()
	}

	return Result{
		Ticker:    f.Ticker,
		Estimates: estimates,
		Low:       low,
		Mid:       marketdata.NewMoneyFromFloat(sum / float64(len(estimates))),
		High:      high,
		AsOf:      f.AsOf,
	}, nil
}

// grahamNumber is √(22.5 × EPS × BVPS). Needs positive earnings and book value.
func grahamNumber(eps, bvps marketdata.Money) (marketdata.Money, bool) {
	e, b := eps.Float64(), bvps.Float64()
	if e <= 0 || b <= 0 {
		return marketdata.Money{}, false
	}
	return marketdata.NewMoneyFromFloat(math.Sqrt(GrahamMultiplier * e * b)), true
}

// peMultiple is Graham's growth formula: EPS × (8.5 + 2g), with the multiple
// clamped to [MinFairPE, MaxFairPE]. Needs positive earnings; an unknown growth
// figure degrades to the conservative no-growth multiple.
func peMultiple(eps marketdata.Money, growthPercent float64) (marketdata.Money, bool) {
	e := eps.Float64()
	if e <= 0 {
		return marketdata.Money{}, false
	}
	multiple := clamp(BaseFairPE+2*growthPercent, MinFairPE, MaxFairPE)
	return marketdata.NewMoneyFromFloat(e * multiple), true
}

// dcf discounts DCFHorizonYears of free cash flow per share grown at the (capped)
// growth rate, plus a Gordon terminal value, at DCFDiscountRate. Needs positive
// free cash flow.
func dcf(fcfps marketdata.Money, growthPercent float64) (marketdata.Money, bool) {
	fcf := fcfps.Float64()
	if fcf <= 0 {
		return marketdata.Money{}, false
	}
	g := growthPercent / 100

	value := 0.0
	projected := fcf
	for year := 1; year <= DCFHorizonYears; year++ {
		projected *= 1 + g
		value += projected / math.Pow(1+DCFDiscountRate, float64(year))
	}
	terminal := projected * (1 + DCFTerminalGrowth) / (DCFDiscountRate - DCFTerminalGrowth)
	value += terminal / math.Pow(1+DCFDiscountRate, DCFHorizonYears)

	return marketdata.NewMoneyFromFloat(value), true
}

// Verdict classifies the blended fair value against a market price.
type Verdict string

const (
	VerdictUndervalued  Verdict = "undervalued"
	VerdictFairlyValued Verdict = "fairly_valued"
	VerdictOvervalued   Verdict = "overvalued"
)

// FairBandPercent is the ± band around the blended mid, as a percent of price,
// inside which an instrument is called fairly valued.
const FairBandPercent = 15.0

// Verdict compares the blended mid estimate to the last traded price. A zero
// price yields VerdictFairlyValued (nothing meaningful to compare against).
func (r Result) Verdict(last marketdata.Money) Verdict {
	if last.IsZero() {
		return VerdictFairlyValued
	}
	upside := (r.Mid.Float64() - last.Float64()) / last.Float64() * 100
	switch {
	case upside > FairBandPercent:
		return VerdictUndervalued
	case upside < -FairBandPercent:
		return VerdictOvervalued
	default:
		return VerdictFairlyValued
	}
}

// clamp bounds v to [lo, hi].
func clamp(v, lo, hi float64) float64 {
	return math.Min(hi, math.Max(lo, v))
}
