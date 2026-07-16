//go:build integration

// Integration tests for the Postgres BarStore. Excluded from the default build;
// run with a database available:
//
//	TEST_DATABASE_URL=postgres://terminal:terminal@localhost:55432/terminal?sslmode=disable \
//	  go test -tags=integration ./internal/infrastructure/postgres/...
//
// They skip (not fail) when no database URL is configured.
package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

func testPool(t *testing.T) *BarStore {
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

	// Ensure the schema exists (idempotent with migration 0002).
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS bars (
		symbol TEXT NOT NULL, interval TEXT NOT NULL, ts TIMESTAMPTZ NOT NULL,
		open_e4 BIGINT NOT NULL, high_e4 BIGINT NOT NULL, low_e4 BIGINT NOT NULL,
		close_e4 BIGINT NOT NULL, volume BIGINT NOT NULL,
		PRIMARY KEY (symbol, interval, ts))`); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	return NewBarStore(pool)
}

func TestBarStoreRoundTrip(t *testing.T) {
	store := testPool(t)
	ctx := context.Background()
	const symbol = "ZZINTEG"
	interval := marketdata.Interval1Day

	// Clean any residue from a prior run, and after this one.
	_, _ = store.pool.Exec(ctx, `DELETE FROM bars WHERE symbol=$1`, symbol)
	t.Cleanup(func() { _, _ = store.pool.Exec(ctx, `DELETE FROM bars WHERE symbol=$1`, symbol) })

	t0 := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	bars := []marketdata.Bar{
		marketdata.NewBar(t0, marketdata.NewMoneyFromFloat(100.1234), marketdata.NewMoneyFromFloat(102),
			marketdata.NewMoneyFromFloat(99), marketdata.NewMoneyFromFloat(101), 1000),
		marketdata.NewBar(t0.Add(24*time.Hour), marketdata.NewMoneyFromFloat(101), marketdata.NewMoneyFromFloat(104),
			marketdata.NewMoneyFromFloat(100.5), marketdata.NewMoneyFromFloat(103.25), 1200),
	}
	if err := store.UpsertBars(ctx, symbol, interval, bars); err != nil {
		t.Fatalf("UpsertBars: %v", err)
	}

	got, err := store.Bars(ctx, symbol, interval, t0, t0.Add(72*time.Hour))
	if err != nil {
		t.Fatalf("Bars: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d bars, want 2", len(got))
	}
	// Exact price round-trip via E4 (100.1234 has 4 decimals — no drift).
	if got[0].Open.E4() != bars[0].Open.E4() {
		t.Errorf("Open round-trip: got %s, want %s", got[0].Open, bars[0].Open)
	}

	// Upsert overwrites in place (a re-fetched forming bar).
	updated := []marketdata.Bar{
		marketdata.NewBar(t0.Add(24*time.Hour), marketdata.NewMoneyFromFloat(101), marketdata.NewMoneyFromFloat(105),
			marketdata.NewMoneyFromFloat(100.5), marketdata.NewMoneyFromFloat(104.9), 1500),
	}
	if err := store.UpsertBars(ctx, symbol, interval, updated); err != nil {
		t.Fatalf("UpsertBars update: %v", err)
	}
	got, _ = store.Bars(ctx, symbol, interval, t0, t0.Add(72*time.Hour))
	if len(got) != 2 {
		t.Fatalf("after update got %d bars, want 2 (upsert, not insert)", len(got))
	}
	if got[1].Close.String() != "104.90" || got[1].Volume != 1500 {
		t.Errorf("bar not updated in place: %+v", got[1])
	}

	// Range filter is half-open [start, end).
	only, _ := store.Bars(ctx, symbol, interval, t0, t0.Add(24*time.Hour))
	if len(only) != 1 {
		t.Errorf("half-open range got %d bars, want 1", len(only))
	}
}
