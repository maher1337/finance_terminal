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

	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/infrastructure/marketdata/alpaca"
	"finance-terminal/server/internal/infrastructure/marketdata/stub"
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

func run(log *slog.Logger) error {
	cfg := config.Load()

	// --- Composition root: choose concrete adapters here. ---
	// Use the Alpaca adapter when API credentials are configured; otherwise fall
	// back to the stub so the app runs (with canned data) out of the box. Both
	// satisfy the same domain port, so nothing downstream changes.
	var provider marketdata.Provider
	if cfg.AlpacaKeyID != "" && cfg.AlpacaSecret != "" {
		provider = alpaca.New(cfg.AlpacaKeyID, cfg.AlpacaSecret)
	} else {
		provider = stub.New()
		log.Warn("no Alpaca credentials set — using stub market-data provider")
	}

	// Application layer (CQRS handlers).
	pingHandler := queries.NewPingHandler(provider)
	getQuoteHandler := queries.NewGetQuoteHandler(provider)

	// Interface layer.
	srv := httpiface.NewServer(log, cfg.AllowedOrigin, pingHandler, getQuoteHandler)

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
