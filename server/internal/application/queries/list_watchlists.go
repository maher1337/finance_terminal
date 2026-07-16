package queries

import (
	"context"
	"fmt"

	"finance-terminal/server/internal/domain/watchlist"
)

// ListWatchlists reads all watchlists as lightweight summaries (no quotes).
type ListWatchlists struct{}

// WatchlistSummary is the read model for the watchlist list/switcher.
type WatchlistSummary struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ListWatchlistsHandler implements QueryHandler[ListWatchlists, []WatchlistSummary].
type ListWatchlistsHandler struct {
	repo watchlist.Repository
}

// NewListWatchlistsHandler wires the handler with a watchlist repository port.
func NewListWatchlistsHandler(repo watchlist.Repository) ListWatchlistsHandler {
	return ListWatchlistsHandler{repo: repo}
}

// Handle returns each watchlist's id, name, and symbol count.
func (h ListWatchlistsHandler) Handle(ctx context.Context, _ ListWatchlists) ([]WatchlistSummary, error) {
	all, err := h.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list watchlists: %w", err)
	}
	out := make([]WatchlistSummary, 0, len(all))
	for _, w := range all {
		out = append(out, WatchlistSummary{
			ID:    w.ID().String(),
			Name:  w.Name(),
			Count: len(w.Symbols()),
		})
	}
	return out, nil
}
