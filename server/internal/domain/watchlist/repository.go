package watchlist

import (
	"context"
	"errors"
)

// ErrNotFound is returned by a Repository when no watchlist exists for an ID.
var ErrNotFound = errors.New("watchlist: not found")

// Repository is the persistence port for Watchlist aggregates. Infrastructure
// adapters (Postgres, in-memory) implement it; application command/query
// handlers depend only on this interface.
type Repository interface {
	// Save persists a watchlist, inserting or updating by ID (the whole
	// aggregate, symbols included).
	Save(ctx context.Context, w *Watchlist) error
	// FindByID loads a watchlist, returning ErrNotFound if it does not exist.
	FindByID(ctx context.Context, id ID) (*Watchlist, error)
	// List returns all watchlists, ordered by name.
	List(ctx context.Context) ([]*Watchlist, error)
	// Delete removes a watchlist by ID. Deleting a missing watchlist is a no-op.
	Delete(ctx context.Context, id ID) error
}
