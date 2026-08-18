// Package config loads runtime configuration from the environment. It is a
// platform concern (not domain) and is read once at the composition root.
package config

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config holds all runtime configuration.
type Config struct {
	// HTTPAddr is the address the API server listens on (e.g. ":8080").
	HTTPAddr string
	// DatabaseURL is the PostgreSQL connection string. Unused in Phase 0 but
	// plumbed so adapters can pick it up as features land.
	DatabaseURL string
	// AllowedOrigin is the CORS origin permitted in development (the Vite dev
	// server). Empty disables CORS.
	AllowedOrigin string
	// AlpacaKeyID / AlpacaSecret configure the Alpaca market-data adapter.
	AlpacaKeyID  string
	AlpacaSecret string
	// AlpacaTradingBaseURL is the Alpaca *trading* API host, source of the asset
	// catalog used for symbol search. It must match the key type: paper keys
	// authenticate only against the paper host, live keys only against the live
	// host. (Market-data quotes use a single host that accepts either.) Defaults
	// to paper, since free-tier signup issues paper keys.
	AlpacaTradingBaseURL string
	// QuoteCacheTTL is how long quotes are cached in front of the provider. A
	// zero/negative value disables caching. Kept short so quotes stay fresh
	// while bursts and repeated lookups are deduplicated.
	QuoteCacheTTL time.Duration
	// FinnhubAPIKey configures the Finnhub fundamentals adapter (fair value).
	// Empty falls back to the stub, as with Alpaca.
	FinnhubAPIKey string
	// FundamentalsCacheTTL is how long fundamentals are cached in front of the
	// provider. Fundamentals change on a reporting cadence, so this is long. A
	// zero/negative value disables caching.
	FundamentalsCacheTTL time.Duration
}

// DefaultAlpacaTradingBaseURL is Alpaca's paper trading host. Override with
// ALPACA_TRADING_BASE_URL=https://api.alpaca.markets for live keys.
const DefaultAlpacaTradingBaseURL = "https://paper-api.alpaca.markets"

// DefaultQuoteCacheTTL is the default quote cache lifetime.
const DefaultQuoteCacheTTL = 2 * time.Second

// DefaultFundamentalsCacheTTL is the default fundamentals cache lifetime.
const DefaultFundamentalsCacheTTL = time.Hour

// Load reads configuration from the environment, applying sensible development
// defaults so the server runs out of the box. A .env file (searched in the
// working directory and its ancestors) is loaded first for local development;
// real environment variables always take precedence over .env.
func Load() Config {
	loadDotEnv()

	return Config{
		HTTPAddr:             env("HTTP_ADDR", ":8080"),
		DatabaseURL:          env("DATABASE_URL", "postgres://terminal:terminal@localhost:55432/terminal?sslmode=disable"),
		AllowedOrigin:        env("ALLOWED_ORIGIN", "http://localhost:5173"),
		AlpacaKeyID:          env("ALPACA_KEY_ID", ""),
		AlpacaSecret:         env("ALPACA_SECRET", ""),
		AlpacaTradingBaseURL: env("ALPACA_TRADING_BASE_URL", DefaultAlpacaTradingBaseURL),
		QuoteCacheTTL:        envDuration("QUOTE_CACHE_TTL", DefaultQuoteCacheTTL),
		FinnhubAPIKey:        env("FINNHUB_API_KEY", ""),
		FundamentalsCacheTTL: envDuration("FUNDAMENTALS_CACHE_TTL", DefaultFundamentalsCacheTTL),
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// envDuration reads a Go duration string (e.g. "2s", "500ms") from the
// environment, falling back when unset or unparseable.
func envDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

// loadDotEnv finds the nearest .env (walking up from the working directory) and
// sets any keys not already present in the environment. It is best-effort: a
// missing or malformed file is silently ignored. Real env vars win, so this is
// safe in production where no .env exists.
func loadDotEnv() {
	path, ok := findDotEnv()
	if !ok {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	for key, val := range parseDotEnv(f) {
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

// parseDotEnv parses KEY=value lines, skipping blanks and # comments and
// trimming surrounding quotes from values.
func parseDotEnv(r io.Reader) map[string]string {
	out := make(map[string]string)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" {
			out[key] = val
		}
	}
	return out
}

// findDotEnv walks up from the working directory looking for a .env file,
// stopping after a few levels (repo root is at most one or two up from the
// server module).
func findDotEnv() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for i := 0; i < 5; i++ {
		candidate := filepath.Join(dir, ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", false
}
