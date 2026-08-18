// Command terminal is the entrypoint and composition root for the finance
// terminal backend. It is the only place where concrete adapters are chosen and
// wired into the application and interface layers; everything below depends on
// ports, not implementations.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"finance-terminal/server/internal/application/commands"
	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
	"finance-terminal/server/internal/domain/watchlist"
	"finance-terminal/server/internal/infrastructure/cache"
	"finance-terminal/server/internal/infrastructure/marketdata/alpaca"
	"finance-terminal/server/internal/infrastructure/marketdata/finnhub"
	"finance-terminal/server/internal/infrastructure/marketdata/stub"
	"finance-terminal/server/internal/infrastructure/memory"
	"finance-terminal/server/internal/infrastructure/postgres"
	httpiface "finance-terminal/server/internal/interfaces/http"
	"finance-terminal/server/internal/platform/config"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if err := run(log); err != nil {
		log.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

// connectDB opens the Postgres pool with a short timeout so a missing database
// degrades gracefully at startup instead of hanging.
func connectDB(dsn string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return postgres.Connect(ctx, dsn)
}

func run(log *slog.Logger) error {
	cfg := config.Load()

	// --- Composition root: choose concrete adapters here. ---
	// Use the Alpaca adapter when API credentials are configured; otherwise fall
	// back to the stub so the app runs (with canned data) out of the box. Both
	// satisfy the same domain ports, so nothing downstream changes. Each concrete
	// adapter implements the quote Provider, InstrumentSearcher, and BarProvider
	// ports; we hold each capability behind its own port.
	var (
		provider marketdata.Provider
		searcher marketdata.InstrumentSearcher
		bars     marketdata.BarProvider
	)
	if cfg.AlpacaKeyID != "" && cfg.AlpacaSecret != "" {
		a := alpaca.New(cfg.AlpacaKeyID, cfg.AlpacaSecret,
			alpaca.WithTradingBaseURL(cfg.AlpacaTradingBaseURL))
		// Front the network-backed quote path with a short TTL cache to absorb
		// bursts/polling and stay under provider rate limits. Search is already
		// cached inside the adapter (asset catalog), so the raw adapter backs it.
		provider = cache.NewQuoteCache(a, cfg.QuoteCacheTTL)
		searcher = a
		bars = a
		log.Info("using Alpaca market-data provider", "quote_cache_ttl", cfg.QuoteCacheTTL)
	} else {
		s := stub.New()
		provider, searcher, bars = s, s, s
		log.Warn("no Alpaca credentials set — using stub market-data provider")
	}

	// Fundamentals (fair value) come from Finnhub — a separate vendor, since
	// Alpaca serves prices only. Fundamentals move on a reporting cadence, so a
	// long TTL cache fronts the adapter. Falls back to the stub without a key.
	var fundamentals valuation.FundamentalsProvider
	if cfg.FinnhubAPIKey != "" {
		fundamentals = cache.NewFundamentalsCache(finnhub.New(cfg.FinnhubAPIKey), cfg.FundamentalsCacheTTL)
		log.Info("using Finnhub fundamentals provider", "fundamentals_cache_ttl", cfg.FundamentalsCacheTTL)
	} else {
		fundamentals = stub.New()
		log.Warn("no Finnhub API key set — using stub fundamentals provider")
	}

	// Connect to Postgres when reachable. Best-effort: without a database, bars
	// are served straight from the provider (uncached) and watchlists fall back
	// to an ephemeral in-memory store, so the app still runs. The pool lives for
	// the process.
	var watchlistRepo watchlist.Repository = memory.NewWatchlistRepo()
	if pool, err := connectDB(cfg.DatabaseURL); err != nil {
		log.Warn("postgres unavailable — bars uncached, watchlists ephemeral (in-memory)", "error", err)
	} else {
		defer pool.Close()
		bars = cache.NewBarCache(bars, postgres.NewBarStore(pool))
		watchlistRepo = postgres.NewWatchlistStore(pool)
		log.Info("postgres connected — bars cached, watchlists persisted")
	}

	// Application layer (CQRS handlers).
	pingHandler := queries.NewPingHandler(provider)
	getQuoteHandler := queries.NewGetQuoteHandler(provider)
	searchHandler := queries.NewSearchInstrumentsHandler(searcher)
	getBarsHandler := queries.NewGetBarsHandler(bars)
	getFairValueHandler := queries.NewGetFairValueHandler(fundamentals, provider)
	watchlistCommands := commands.NewWatchlistHandler(watchlistRepo)
	listWatchlistsHandler := queries.NewListWatchlistsHandler(watchlistRepo)
	getWatchlistHandler := queries.NewGetWatchlistHandler(watchlistRepo, provider)

	// Interface layer.
	srv := httpiface.NewServer(httpiface.Deps{
		Log:            log,
		AllowedOrigin:  cfg.AllowedOrigin,
		Ping:           pingHandler,
		GetQuote:       getQuoteHandler,
		Search:         searchHandler,
		GetBars:        getBarsHandler,
		GetFairValue:   getFairValueHandler,
		Watchlists:     watchlistCommands,
		ListWatchlists: listWatchlistsHandler,
		GetWatchlist:   getWatchlistHandler,
	})

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Run the server until an interrupt, then shut down gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTPAddr, "provider", provider.Name())
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}
