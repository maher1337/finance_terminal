package watchlist

import (
	"errors"
	"strings"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
)

func mustID(t *testing.T, s string) ID {
	t.Helper()
	id, err := NewID(s)
	if err != nil {
		t.Fatalf("NewID(%q): %v", s, err)
	}
	return id
}

func ticker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", s, err)
	}
	return tk
}

func TestNewID(t *testing.T) {
	if _, err := NewID("  "); !errors.Is(err, ErrEmptyID) {
		t.Errorf("NewID(blank) err = %v, want ErrEmptyID", err)
	}
	id, err := NewID("  abc-123 ")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	if id.String() != "abc-123" {
		t.Errorf("String() = %q, want trimmed", id.String())
	}
}

func TestNewWatchlistValidation(t *testing.T) {
	id := mustID(t, "wl-1")

	if _, err := New(id, "   "); !errors.Is(err, ErrNameEmpty) {
		t.Errorf("empty name err = %v, want ErrNameEmpty", err)
	}
	if _, err := New(id, strings.Repeat("x", 101)); !errors.Is(err, ErrNameTooLong) {
		t.Errorf("long name err = %v, want ErrNameTooLong", err)
	}
	w, err := New(id, "  Tech  ")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if w.Name() != "Tech" {
		t.Errorf("Name() = %q, want trimmed", w.Name())
	}
	if len(w.Symbols()) != 0 {
		t.Errorf("new watchlist should have no symbols, got %d", len(w.Symbols()))
	}
}

func TestWatchlistAddRemove(t *testing.T) {
	w, _ := New(mustID(t, "wl-1"), "Tech")
	aapl, msft := ticker(t, "AAPL"), ticker(t, "MSFT")

	if err := w.Add(aapl); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := w.Add(msft); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := w.Add(aapl); !errors.Is(err, ErrDuplicateSymbol) {
		t.Errorf("duplicate Add err = %v, want ErrDuplicateSymbol", err)
	}

	// Order preserved.
	got := w.Symbols()
	if len(got) != 2 || got[0] != aapl || got[1] != msft {
		t.Fatalf("symbols = %v, want [AAPL MSFT]", got)
	}

	if err := w.Remove(aapl); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := w.Remove(aapl); !errors.Is(err, ErrSymbolNotPresent) {
		t.Errorf("removing absent err = %v, want ErrSymbolNotPresent", err)
	}
	got = w.Symbols()
	if len(got) != 1 || got[0] != msft {
		t.Errorf("after remove symbols = %v, want [MSFT]", got)
	}
}

func TestWatchlistSymbolsIsCopy(t *testing.T) {
	w, _ := New(mustID(t, "wl-1"), "Tech")
	_ = w.Add(ticker(t, "AAPL"))
	got := w.Symbols()
	got[0] = ticker(t, "ZZZZ") // mutate the returned slice
	if w.Symbols()[0].String() != "AAPL" {
		t.Error("Symbols() must return a copy; aggregate state was mutated")
	}
}

func TestWatchlistRename(t *testing.T) {
	w, _ := New(mustID(t, "wl-1"), "Tech")
	if err := w.Rename("  Semis "); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if w.Name() != "Semis" {
		t.Errorf("Name() = %q, want Semis", w.Name())
	}
	if err := w.Rename(""); !errors.Is(err, ErrNameEmpty) {
		t.Errorf("rename empty err = %v, want ErrNameEmpty", err)
	}
	if w.Name() != "Semis" {
		t.Error("failed rename must not change the name")
	}
}

func TestReconstitute(t *testing.T) {
	syms := []marketdata.Ticker{ticker(t, "AAPL"), ticker(t, "MSFT")}
	w := Reconstitute(mustID(t, "wl-1"), "Tech", syms)
	syms[0] = ticker(t, "ZZZZ") // mutate the input slice
	if w.Symbols()[0].String() != "AAPL" {
		t.Error("Reconstitute must copy the symbols slice")
	}
}
