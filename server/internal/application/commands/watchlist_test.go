package commands

import (
	"context"
	"errors"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// fakeRepo is an in-memory watchlist.Repository for handler tests.
type fakeRepo struct {
	items   map[string]*watchlist.Watchlist
	saveErr error
}

func newFakeRepo() *fakeRepo { return &fakeRepo{items: map[string]*watchlist.Watchlist{}} }

func (r *fakeRepo) Save(_ context.Context, w *watchlist.Watchlist) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.items[w.ID().String()] = w
	return nil
}

func (r *fakeRepo) FindByID(_ context.Context, id watchlist.ID) (*watchlist.Watchlist, error) {
	w, ok := r.items[id.String()]
	if !ok {
		return nil, watchlist.ErrNotFound
	}
	return w, nil
}

func (r *fakeRepo) List(context.Context) ([]*watchlist.Watchlist, error) {
	out := make([]*watchlist.Watchlist, 0, len(r.items))
	for _, w := range r.items {
		out = append(out, w)
	}
	return out, nil
}

func (r *fakeRepo) Delete(_ context.Context, id watchlist.ID) error {
	delete(r.items, id.String())
	return nil
}

func symbolsOf(t *testing.T, repo *fakeRepo, id string) []string {
	t.Helper()
	wid, _ := watchlist.NewID(id)
	w, err := repo.FindByID(context.Background(), wid)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	var out []string
	for _, s := range w.Symbols() {
		out = append(out, s.String())
	}
	return out
}

func TestCreateWatchlist(t *testing.T) {
	repo := newFakeRepo()
	h := NewWatchlistHandler(repo)

	if err := h.Create(context.Background(), CreateWatchlist{ID: "wl-1", Name: "Tech"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	wid, _ := watchlist.NewID("wl-1")
	w, err := repo.FindByID(context.Background(), wid)
	if err != nil {
		t.Fatalf("not saved: %v", err)
	}
	if w.Name() != "Tech" {
		t.Errorf("Name = %q, want Tech", w.Name())
	}
}

func TestCreateWatchlistValidation(t *testing.T) {
	h := NewWatchlistHandler(newFakeRepo())
	if err := h.Create(context.Background(), CreateWatchlist{ID: "", Name: "Tech"}); !errors.Is(err, watchlist.ErrEmptyID) {
		t.Errorf("empty id err = %v, want ErrEmptyID", err)
	}
	if err := h.Create(context.Background(), CreateWatchlist{ID: "wl-1", Name: "  "}); !errors.Is(err, watchlist.ErrNameEmpty) {
		t.Errorf("empty name err = %v, want ErrNameEmpty", err)
	}
}

func TestRenameWatchlist(t *testing.T) {
	repo := newFakeRepo()
	h := NewWatchlistHandler(repo)
	_ = h.Create(context.Background(), CreateWatchlist{ID: "wl-1", Name: "Tech"})

	if err := h.Rename(context.Background(), RenameWatchlist{ID: "wl-1", Name: "Semis"}); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	wid, _ := watchlist.NewID("wl-1")
	w, _ := repo.FindByID(context.Background(), wid)
	if w.Name() != "Semis" {
		t.Errorf("Name = %q, want Semis", w.Name())
	}

	if err := h.Rename(context.Background(), RenameWatchlist{ID: "missing", Name: "X"}); !errors.Is(err, watchlist.ErrNotFound) {
		t.Errorf("rename missing err = %v, want ErrNotFound", err)
	}
}

func TestDeleteWatchlist(t *testing.T) {
	repo := newFakeRepo()
	h := NewWatchlistHandler(repo)
	_ = h.Create(context.Background(), CreateWatchlist{ID: "wl-1", Name: "Tech"})

	if err := h.Delete(context.Background(), DeleteWatchlist{ID: "wl-1"}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.FindByID(context.Background(), mustID(t)); err == nil {
		t.Error("watchlist still present after delete")
	}
}

func mustID(t *testing.T) watchlist.ID {
	t.Helper()
	id, _ := watchlist.NewID("wl-1")
	return id
}

func TestAddAndRemoveInstrument(t *testing.T) {
	repo := newFakeRepo()
	h := NewWatchlistHandler(repo)
	_ = h.Create(context.Background(), CreateWatchlist{ID: "wl-1", Name: "Tech"})

	if err := h.AddInstrument(context.Background(), AddInstrument{ID: "wl-1", Symbol: "aapl"}); err != nil {
		t.Fatalf("AddInstrument: %v", err)
	}
	if err := h.AddInstrument(context.Background(), AddInstrument{ID: "wl-1", Symbol: "MSFT"}); err != nil {
		t.Fatalf("AddInstrument: %v", err)
	}
	if got := symbolsOf(t, repo, "wl-1"); len(got) != 2 || got[0] != "AAPL" || got[1] != "MSFT" {
		t.Fatalf("symbols = %v, want [AAPL MSFT]", got)
	}

	// Duplicate is rejected by the aggregate.
	if err := h.AddInstrument(context.Background(), AddInstrument{ID: "wl-1", Symbol: "AAPL"}); !errors.Is(err, watchlist.ErrDuplicateSymbol) {
		t.Errorf("duplicate err = %v, want ErrDuplicateSymbol", err)
	}

	// Invalid symbol rejected before touching the repo.
	if err := h.AddInstrument(context.Background(), AddInstrument{ID: "wl-1", Symbol: "not valid!"}); !errors.Is(err, marketdata.ErrInvalidTicker) {
		t.Errorf("invalid symbol err = %v, want ErrInvalidTicker", err)
	}

	if err := h.RemoveInstrument(context.Background(), RemoveInstrument{ID: "wl-1", Symbol: "aapl"}); err != nil {
		t.Fatalf("RemoveInstrument: %v", err)
	}
	if got := symbolsOf(t, repo, "wl-1"); len(got) != 1 || got[0] != "MSFT" {
		t.Errorf("symbols = %v, want [MSFT]", got)
	}
}

func TestAddInstrumentMissingWatchlist(t *testing.T) {
	h := NewWatchlistHandler(newFakeRepo())
	if err := h.AddInstrument(context.Background(), AddInstrument{ID: "nope", Symbol: "AAPL"}); !errors.Is(err, watchlist.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
