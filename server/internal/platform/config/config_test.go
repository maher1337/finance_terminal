package config

import (
	"strings"
	"testing"
)

func TestParseDotEnv(t *testing.T) {
	in := strings.NewReader(`
# a comment
HTTP_ADDR=:9090

DATABASE_URL=postgres://u:p@localhost:55432/db?sslmode=disable
QUOTED="quoted value"
SINGLE='single'
  SPACED  =  trimmed
NO_VALUE=
malformed line without equals
`)

	got := parseDotEnv(in)

	want := map[string]string{
		"HTTP_ADDR":    ":9090",
		"DATABASE_URL": "postgres://u:p@localhost:55432/db?sslmode=disable",
		"QUOTED":       "quoted value",
		"SINGLE":       "single",
		"SPACED":       "trimmed",
		"NO_VALUE":     "",
	}

	if len(got) != len(want) {
		t.Fatalf("parsed %d keys, want %d: %v", len(got), len(want), got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("key %q = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["malformed line without equals"]; ok {
		t.Error("malformed line was parsed but should have been skipped")
	}
}

func TestLoadAlpacaTradingBaseURL(t *testing.T) {
	t.Run("defaults to the paper host when unset", func(t *testing.T) {
		t.Setenv("ALPACA_TRADING_BASE_URL", "")
		if got := Load().AlpacaTradingBaseURL; got != DefaultAlpacaTradingBaseURL {
			t.Errorf("AlpacaTradingBaseURL = %q, want default %q", got, DefaultAlpacaTradingBaseURL)
		}
	})

	t.Run("honors an explicit override", func(t *testing.T) {
		t.Setenv("ALPACA_TRADING_BASE_URL", "https://api.alpaca.markets")
		if got := Load().AlpacaTradingBaseURL; got != "https://api.alpaca.markets" {
			t.Errorf("AlpacaTradingBaseURL = %q, want the live host", got)
		}
	})
}

func TestEnvFallback(t *testing.T) {
	t.Setenv("SOME_KEY", "set")
	if got := env("SOME_KEY", "fallback"); got != "set" {
		t.Errorf("env() = %q, want %q", got, "set")
	}
	if got := env("DEFINITELY_UNSET_KEY_xyz", "fallback"); got != "fallback" {
		t.Errorf("env() = %q, want %q", got, "fallback")
	}
}
