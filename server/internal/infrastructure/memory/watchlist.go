// Package memory holds in-memory implementations of domain repository ports,
// used as a fallback when no database is configured (state is process-local and
// ephemeral) and as a simple double in development.
package memory

import (
	"context"
	"sort"
	"sync"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// WatchlistRepo is a concurrency-safe, in-memory watchlist.Repository. It stores
// snapshots and hands back freshly reconstituted aggregates, so stored state is
// never aliased by callers.
type WatchlistRepo struct {
	mu    sync.RWMutex
	items map[string]entry
}

type entry struct {
	id      watchlist.ID
	name    string
	symbols []marketdata.Ticker
}

// compile-time assertion that it satisfies the port.
var _ watchlist.Repository = (*WatchlistRepo)(nil)

// NewWatchlistRepo builds an empty in-memory repository.
func NewWatchlistRepo() *WatchlistRepo {
	return &WatchlistRepo{items: make(map[string]entry)}
}

// Save snapshots the aggregate under its ID.
func (r *WatchlistRepo) Save(_ context.Context, w *watchlist.Watchlist) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[w.ID().String()] = entry{id: w.ID(), name: w.Name(), symbols: w.Symbols()}
	return nil
}

// FindByID reconstitutes the stored watchlist, or returns ErrNotFound.
func (r *WatchlistRepo) FindByID(_ context.Context, id watchlist.ID) (*watchlist.Watchlist, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.items[id.String()]
	if !ok {
		return nil, watchlist.ErrNotFound
	}
	return watchlist.Reconstitute(e.id, e.name, e.symbols), nil
}

// List returns all watchlists ordered by name.
func (r *WatchlistRepo) List(_ context.Context) ([]*watchlist.Watchlist, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*watchlist.Watchlist, 0, len(r.items))
	for _, e := range r.items {
		out = append(out, watchlist.Reconstitute(e.id, e.name, e.symbols))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

// Delete removes a watchlist; a missing ID is a no-op.
func (r *WatchlistRepo) Delete(_ context.Context, id watchlist.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id.String())
	return nil
}
