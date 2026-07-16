package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"finance-terminal/server/internal/domain/marketdata"
)

// BarStore persists historical OHLCV bars. Prices are stored as scaled integers
// (Money.E4) for exact round-tripping. It satisfies the cache.BarStore port
// consumed by the bar-cache decorator.
type BarStore struct {
	pool *pgxpool.Pool
}

// NewBarStore builds a BarStore over the given pool.
func NewBarStore(pool *pgxpool.Pool) *BarStore { return &BarStore{pool: pool} }

// Bars returns stored bars for [start, end) in ascending time order.
func (s *BarStore) Bars(ctx context.Context, symbol string, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT ts, open_e4, high_e4, low_e4, close_e4, volume
		   FROM bars
		  WHERE symbol = $1 AND interval = $2 AND ts >= $3 AND ts < $4
		  ORDER BY ts ASC`,
		symbol, string(interval), start.UTC(), end.UTC())
	if err != nil {
		return nil, fmt.Errorf("postgres: query bars: %w", err)
	}
	defer rows.Close()

	var bars []marketdata.Bar
	for rows.Next() {
		var ts time.Time
		var o, h, l, c, vol int64
		if err := rows.Scan(&ts, &o, &h, &l, &c, &vol); err != nil {
			return nil, fmt.Errorf("postgres: scan bar: %w", err)
		}
		bars = append(bars, marketdata.NewBar(
			ts.UTC(),
			marketdata.MoneyFromE4(o),
			marketdata.MoneyFromE4(h),
			marketdata.MoneyFromE4(l),
			marketdata.MoneyFromE4(c),
			vol,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate bars: %w", err)
	}
	return bars, nil
}

// UpsertBars inserts or updates bars keyed by (symbol, interval, ts). A re-fetch
// of a still-forming bar therefore overwrites the prior values in place.
func (s *BarStore) UpsertBars(ctx context.Context, symbol string, interval marketdata.BarInterval, bars []marketdata.Bar) error {
	if len(bars) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, b := range bars {
		batch.Queue(
			`INSERT INTO bars (symbol, interval, ts, open_e4, high_e4, low_e4, close_e4, volume)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT (symbol, interval, ts) DO UPDATE SET
			   open_e4  = EXCLUDED.open_e4,
			   high_e4  = EXCLUDED.high_e4,
			   low_e4   = EXCLUDED.low_e4,
			   close_e4 = EXCLUDED.close_e4,
			   volume   = EXCLUDED.volume`,
			symbol, string(interval), b.Time.UTC(),
			b.Open.E4(), b.High.E4(), b.Low.E4(), b.Close.E4(), b.Volume,
		)
	}

	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range bars {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("postgres: upsert bar: %w", err)
		}
	}
	return nil
}
