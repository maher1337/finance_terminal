// Package config loads runtime configuration from the environment. It is a
// platform concern (not domain) and is read once at the composition root.
package config

import "os"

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
	AlpacaKeyID string
	AlpacaSecret string
}

// Load reads configuration from the environment, applying sensible development
// defaults so the server runs out of the box.
func Load() Config {
	return Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://terminal:terminal@localhost:55432/terminal?sslmode=disable"),
		AllowedOrigin: env("ALLOWED_ORIGIN", "http://localhost:5173"),
		AlpacaKeyID:   env("ALPACA_KEY_ID", ""),
		AlpacaSecret:  env("ALPACA_SECRET", ""),
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
