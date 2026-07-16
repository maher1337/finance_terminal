package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// WatchlistStore persists Watchlist aggregates across two tables (watchlists +
// watchlist_items). It satisfies watchlist.Repository.
type WatchlistStore struct {
	pool *pgxpool.Pool
}

// compile-time assertion that it satisfies the port.
var _ watchlist.Repository = (*WatchlistStore)(nil)

// NewWatchlistStore builds a WatchlistStore over the given pool.
func NewWatchlistStore(pool *pgxpool.Pool) *WatchlistStore {
	return &WatchlistStore{pool: pool}
}

// Save upserts the watchlist and replaces its items atomically, so the persisted
// order always matches the aggregate.
func (s *WatchlistStore) Save(ctx context.Context, w *watchlist.Watchlist) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}
	defer tx.Rollback(ctx) // no-op after a successful commit

	id := w.ID().String()
	if _, err := tx.Exec(ctx,
		`INSERT INTO watchlists (id, name) VALUES ($1, $2)
		 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`,
		id, w.Name()); err != nil {
		return fmt.Errorf("postgres: upsert watchlist: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM watchlist_items WHERE watchlist_id = $1`, id); err != nil {
		return fmt.Errorf("postgres: clear items: %w", err)
	}
	for pos, sym := range w.Symbols() {
		if _, err := tx.Exec(ctx,
			`INSERT INTO watchlist_items (watchlist_id, symbol, position) VALUES ($1, $2, $3)`,
			id, sym.String(), pos); err != nil {
			return fmt.Errorf("postgres: insert item %s: %w", sym, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: commit: %w", err)
	}
	return nil
}

// FindByID loads a watchlist and its ordered symbols, or ErrNotFound.
func (s *WatchlistStore) FindByID(ctx context.Context, id watchlist.ID) (*watchlist.Watchlist, error) {
	var name string
	err := s.pool.QueryRow(ctx, `SELECT name FROM watchlists WHERE id = $1`, id.String()).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, watchlist.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: query watchlist: %w", err)
	}

	rows, err := s.pool.Query(ctx,
		`SELECT symbol FROM watchlist_items WHERE watchlist_id = $1 ORDER BY position ASC`, id.String())
	if err != nil {
		return nil, fmt.Errorf("postgres: query items: %w", err)
	}
	defer rows.Close()

	var symbols []marketdata.Ticker
	for rows.Next() {
		var sym string
		if err := rows.Scan(&sym); err != nil {
			return nil, fmt.Errorf("postgres: scan item: %w", err)
		}
		if tk, err := marketdata.NewTicker(sym); err == nil {
			symbols = append(symbols, tk) // skip anything no longer a valid ticker
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate items: %w", err)
	}
	return watchlist.Reconstitute(id, name, symbols), nil
}

// List returns all watchlists (ordered by name) with their ordered symbols,
// assembled from a single join.
func (s *WatchlistStore) List(ctx context.Context) ([]*watchlist.Watchlist, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT w.id, w.name, i.symbol
		   FROM watchlists w
		   LEFT JOIN watchlist_items i ON i.watchlist_id = w.id
		  ORDER BY w.name ASC, w.id ASC, i.position ASC`)
	if err != nil {
		return nil, fmt.Errorf("postgres: query watchlists: %w", err)
	}
	defer rows.Close()

	type acc struct {
		id      watchlist.ID
		name    string
		symbols []marketdata.Ticker
	}
	var order []string
	byID := map[string]*acc{}

	for rows.Next() {
		var id, name string
		var symbol *string // NULL for a watchlist with no items (LEFT JOIN)
		if err := rows.Scan(&id, &name, &symbol); err != nil {
			return nil, fmt.Errorf("postgres: scan row: %w", err)
		}
		a, ok := byID[id]
		if !ok {
			wid, err := watchlist.NewID(id)
			if err != nil {
				continue // skip corrupt id defensively
			}
			a = &acc{id: wid, name: name}
			byID[id] = a
			order = append(order, id)
		}
		if symbol != nil {
			if tk, err := marketdata.NewTicker(*symbol); err == nil {
				a.symbols = append(a.symbols, tk)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate rows: %w", err)
	}

	out := make([]*watchlist.Watchlist, 0, len(order))
	for _, id := range order {
		a := byID[id]
		out = append(out, watchlist.Reconstitute(a.id, a.name, a.symbols))
	}
	return out, nil
}

// Delete removes a watchlist (items cascade). A missing ID is a no-op.
func (s *WatchlistStore) Delete(ctx context.Context, id watchlist.ID) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM watchlists WHERE id = $1`, id.String()); err != nil {
		return fmt.Errorf("postgres: delete watchlist: %w", err)
	}
	return nil
}
