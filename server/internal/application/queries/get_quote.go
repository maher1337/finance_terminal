package queries

import (
	"context"
	"fmt"

	"finance-terminal/server/internal/domain/marketdata"
)

// GetQuote asks for the latest quote for a symbol. The raw symbol is validated
// into a domain Ticker by the handler.
type GetQuote struct {
	Symbol string
}

// QuoteResult is the read model returned to the UI. Prices are floats for JSON;
// the domain keeps them as exact Money internally.
type QuoteResult struct {
	Symbol        string  `json:"symbol"`
	Last          float64 `json:"last"`
	PrevClose     float64 `json:"prevClose"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	Volume        int64   `json:"volume"`
	Time          string  `json:"time"` // RFC3339
}

// GetQuoteHandler implements application.QueryHandler[GetQuote, QuoteResult].
type GetQuoteHandler struct {
	provider marketdata.Provider
}

// NewGetQuoteHandler wires the handler with a market-data provider port.
func NewGetQuoteHandler(p marketdata.Provider) GetQuoteHandler {
	return GetQuoteHandler{provider: p}
}

// Handle validates the symbol, fetches the quote via the provider port, and maps
// the domain Quote to a UI read model.
func (h GetQuoteHandler) Handle(ctx context.Context, q GetQuote) (QuoteResult, error) {
	ticker, err := marketdata.NewTicker(q.Symbol)
	if err != nil {
		return QuoteResult{}, fmt.Errorf("get quote: %w", err)
	}

	quote, err := h.provider.GetQuote(ctx, ticker)
	if err != nil {
		return QuoteResult{}, fmt.Errorf("get quote %s: %w", ticker, err)
	}

	return QuoteResult{
		Symbol:        quote.Ticker.String(),
		Last:          quote.Last.Float64(),
		PrevClose:     quote.PrevClose.Float64(),
		Change:        quote.Change.Float64(),
		ChangePercent: quote.ChangePercent,
		Volume:        quote.Volume,
		Time:          quote.Time.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}
