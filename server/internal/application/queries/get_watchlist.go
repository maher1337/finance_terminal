package queries

import (
	"context"
	"fmt"
	"sync"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// GetWatchlist reads a single watchlist joined with a live quote per symbol —
// the read model behind the watchlist grid.
type GetWatchlist struct {
	ID string
}

// WatchlistItemView is one row: the symbol plus its current quote. QuoteOK is
// false when the quote could not be fetched, so one bad symbol never fails the
// whole grid.
type WatchlistItemView struct {
	Symbol        string  `json:"symbol"`
	Last          float64 `json:"last"`
	PrevClose     float64 `json:"prevClose"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	Volume        int64   `json:"volume"`
	Time          string  `json:"time"` // RFC3339
	QuoteOK       bool    `json:"quoteOk"`
}

// WatchlistView is the full read model returned to the UI.
type WatchlistView struct {
	ID    string              `json:"id"`
	Name  string              `json:"name"`
	Items []WatchlistItemView `json:"items"`
}

// maxQuoteConcurrency bounds the fan-out of per-symbol quote fetches.
const maxQuoteConcurrency = 8

// GetWatchlistHandler implements QueryHandler[GetWatchlist, WatchlistView]. It
// reads the watchlist from the repository and enriches each symbol with a quote
// from the market-data provider — a read joining two ports, never mutating.
type GetWatchlistHandler struct {
	repo     watchlist.Repository
	provider marketdata.Provider
}

// NewGetWatchlistHandler wires the handler with the repository and quote port.
func NewGetWatchlistHandler(repo watchlist.Repository, provider marketdata.Provider) GetWatchlistHandler {
	return GetWatchlistHandler{repo: repo, provider: provider}
}

// Handle loads the watchlist and fetches a quote per symbol concurrently
// (bounded), preserving symbol order.
func (h GetWatchlistHandler) Handle(ctx context.Context, q GetWatchlist) (WatchlistView, error) {
	id, err := watchlist.NewID(q.ID)
	if err != nil {
		return WatchlistView{}, fmt.Errorf("get watchlist: %w", err)
	}
	w, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return WatchlistView{}, fmt.Errorf("get watchlist %s: %w", id, err)
	}

	symbols := w.Symbols()
	items := make([]WatchlistItemView, len(symbols))

	sem := make(chan struct{}, maxQuoteConcurrency)
	var wg sync.WaitGroup
	for i, s := range symbols {
		wg.Add(1)
		go func(i int, s marketdata.Ticker) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			items[i] = h.itemFor(ctx, s) // distinct index — no shared write
		}(i, s)
	}
	wg.Wait()

	return WatchlistView{ID: id.String(), Name: w.Name(), Items: items}, nil
}

// itemFor fetches a symbol's quote, degrading to QuoteOK=false on error so the
// symbol still appears in the grid.
func (h GetWatchlistHandler) itemFor(ctx context.Context, s marketdata.Ticker) WatchlistItemView {
	quote, err := h.provider.GetQuote(ctx, s)
	if err != nil {
		return WatchlistItemView{Symbol: s.String(), QuoteOK: false}
	}
	return WatchlistItemView{
		Symbol:        s.String(),
		Last:          quote.Last.Float64(),
		PrevClose:     quote.PrevClose.Float64(),
		Change:        quote.Change.Float64(),
		ChangePercent: quote.ChangePercent,
		Volume:        quote.Volume,
		Time:          quote.Time.Format("2006-01-02T15:04:05Z07:00"),
		QuoteOK:       true,
	}
}
