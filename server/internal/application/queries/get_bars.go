package queries

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// ErrInvalidRange is returned when the requested range preset is not recognized.
var ErrInvalidRange = errors.New("queries: invalid range")

// GetBars asks for a historical OHLCV series for a symbol over a named range
// preset (e.g. "1M"). The preset determines both the lookback window and the
// bar interval; the UI never picks an interval directly.
type GetBars struct {
	Symbol string
	Range  string
}

// BarDTO is one OHLCV candle in the read model. Prices are floats for JSON; the
// domain keeps them as exact Money internally.
type BarDTO struct {
	Time   string  `json:"time"` // RFC3339
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// BarsResult is the read model returned to the UI: the resolved range/interval
// plus the series.
type BarsResult struct {
	Symbol   string   `json:"symbol"`
	Range    string   `json:"range"`
	Interval string   `json:"interval"`
	Bars     []BarDTO `json:"bars"`
}

// rangePreset maps a UI range to a bar interval and how far back to look.
type rangePreset struct {
	interval marketdata.BarInterval
	lookback time.Duration
}

const day = 24 * time.Hour

// rangePresets defines the selectable ranges. Intraday intervals for short
// windows, daily/weekly for longer ones — matching how a terminal shows them.
var rangePresets = map[string]rangePreset{
	"1D": {marketdata.Interval5Min, 1 * day},
	"5D": {marketdata.Interval30Min, 5 * day},
	"1M": {marketdata.Interval1Day, 31 * day},
	"6M": {marketdata.Interval1Day, 183 * day},
	"1Y": {marketdata.Interval1Day, 365 * day},
	"5Y": {marketdata.Interval1Week, 5 * 365 * day},
}

// GetBarsHandler implements application.QueryHandler[GetBars, BarsResult].
type GetBarsHandler struct {
	bars marketdata.BarProvider
	now  func() time.Time
}

// NewGetBarsHandler wires the handler with a historical-bars port.
func NewGetBarsHandler(b marketdata.BarProvider) GetBarsHandler {
	return GetBarsHandler{bars: b, now: time.Now}
}

// Handle validates the symbol, resolves the range preset into an interval and
// [start, end) window, fetches via the port, and maps to the read model.
func (h GetBarsHandler) Handle(ctx context.Context, q GetBars) (BarsResult, error) {
	ticker, err := marketdata.NewTicker(q.Symbol)
	if err != nil {
		return BarsResult{}, fmt.Errorf("get bars: %w", err)
	}

	rng := strings.ToUpper(strings.TrimSpace(q.Range))
	preset, ok := rangePresets[rng]
	if !ok {
		return BarsResult{}, fmt.Errorf("get bars %s: %q: %w", ticker, q.Range, ErrInvalidRange)
	}

	end := h.now()
	start := end.Add(-preset.lookback)

	bars, err := h.bars.GetBars(ctx, ticker, preset.interval, start, end)
	if err != nil {
		return BarsResult{}, fmt.Errorf("get bars %s (%s): %w", ticker, rng, err)
	}

	dtos := make([]BarDTO, 0, len(bars))
	for _, b := range bars {
		dtos = append(dtos, BarDTO{
			Time:   b.Time.UTC().Format(time.RFC3339),
			Open:   b.Open.Float64(),
			High:   b.High.Float64(),
			Low:    b.Low.Float64(),
			Close:  b.Close.Float64(),
			Volume: b.Volume,
		})
	}

	return BarsResult{
		Symbol:   ticker.String(),
		Range:    rng,
		Interval: preset.interval.String(),
		Bars:     dtos,
	}, nil
}
