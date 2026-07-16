//go:build integration

package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

func testWatchlistStore(t *testing.T) (*WatchlistStore, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("no TEST_DATABASE_URL/DATABASE_URL set; skipping Postgres integration test")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS watchlists (
			id TEXT PRIMARY KEY, name TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now());
		CREATE TABLE IF NOT EXISTS watchlist_items (
			watchlist_id TEXT NOT NULL REFERENCES watchlists(id) ON DELETE CASCADE,
			symbol TEXT NOT NULL, position INTEGER NOT NULL,
			PRIMARY KEY (watchlist_id, symbol));`); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	return NewWatchlistStore(pool), pool
}

func tk(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	x, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestWatchlistStoreRoundTrip(t *testing.T) {
	store, pool := testWatchlistStore(t)
	ctx := context.Background()
	const id = "zzinteg-wl"
	_, _ = pool.Exec(ctx, `DELETE FROM watchlists WHERE id=$1`, id)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM watchlists WHERE id=$1`, id) })

	wid, _ := watchlist.NewID(id)
	w := watchlist.Reconstitute(wid, "Integ", []marketdata.Ticker{tk(t, "AAPL"), tk(t, "MSFT")})
	if err := store.Save(ctx, w); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := store.FindByID(ctx, wid)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Name() != "Integ" || len(got.Symbols()) != 2 || got.Symbols()[0].String() != "AAPL" {
		t.Fatalf("loaded = %q %v", got.Name(), got.Symbols())
	}

	// Save again with a changed name + symbols: items are replaced, order kept.
	w2 := watchlist.Reconstitute(wid, "Integ2", []marketdata.Ticker{tk(t, "NVDA"), tk(t, "AAPL"), tk(t, "TSLA")})
	if err := store.Save(ctx, w2); err != nil {
		t.Fatalf("re-Save: %v", err)
	}
	got, _ = store.FindByID(ctx, wid)
	if got.Name() != "Integ2" || len(got.Symbols()) != 3 || got.Symbols()[0].String() != "NVDA" {
		t.Errorf("after re-save = %q %v", got.Name(), got.Symbols())
	}

	// Delete cascades to items.
	if err := store.Delete(ctx, wid); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.FindByID(ctx, wid); err == nil {
		t.Error("expected ErrNotFound after delete")
	}
	var itemCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM watchlist_items WHERE watchlist_id=$1`, id).Scan(&itemCount)
	if itemCount != 0 {
		t.Errorf("items not cascaded: %d remain", itemCount)
	}
}
