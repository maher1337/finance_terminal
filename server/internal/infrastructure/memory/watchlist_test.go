package memory

import (
	"context"
	"errors"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

func mk(t *testing.T, id, name string, symbols ...string) *watchlist.Watchlist {
	t.Helper()
	wid, err := watchlist.NewID(id)
	if err != nil {
		t.Fatal(err)
	}
	var tks []marketdata.Ticker
	for _, s := range symbols {
		tk, err := marketdata.NewTicker(s)
		if err != nil {
			t.Fatal(err)
		}
		tks = append(tks, tk)
	}
	return watchlist.Reconstitute(wid, name, tks)
}

func TestWatchlistRepoSaveFindDelete(t *testing.T) {
	repo := NewWatchlistRepo()
	ctx := context.Background()

	if err := repo.Save(ctx, mk(t, "wl-1", "Tech", "AAPL", "MSFT")); err != nil {
		t.Fatalf("Save: %v", err)
	}

	id, _ := watchlist.NewID("wl-1")
	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Name() != "Tech" || len(got.Symbols()) != 2 {
		t.Errorf("loaded = %q/%d symbols", got.Name(), len(got.Symbols()))
	}

	// Mutating the returned aggregate must not affect stored state.
	_ = got.Add(mustTicker(t, "NVDA"))
	reloaded, _ := repo.FindByID(ctx, id)
	if len(reloaded.Symbols()) != 2 {
		t.Error("stored state was aliased; expected 2 symbols")
	}

	if err := repo.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.FindByID(ctx, id); !errors.Is(err, watchlist.ErrNotFound) {
		t.Errorf("after delete err = %v, want ErrNotFound", err)
	}
}

func TestWatchlistRepoListSortedByName(t *testing.T) {
	repo := NewWatchlistRepo()
	ctx := context.Background()
	_ = repo.Save(ctx, mk(t, "b", "Zeta"))
	_ = repo.Save(ctx, mk(t, "a", "Alpha"))
	_ = repo.Save(ctx, mk(t, "c", "Mid"))

	all, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := []string{all[0].Name(), all[1].Name(), all[2].Name()}
	if got[0] != "Alpha" || got[1] != "Mid" || got[2] != "Zeta" {
		t.Errorf("order = %v, want [Alpha Mid Zeta]", got)
	}
}

func TestWatchlistRepoFindMissing(t *testing.T) {
	repo := NewWatchlistRepo()
	id, _ := watchlist.NewID("nope")
	if _, err := repo.FindByID(context.Background(), id); !errors.Is(err, watchlist.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func mustTicker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}
