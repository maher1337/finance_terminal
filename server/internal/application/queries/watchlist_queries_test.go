package queries

import (
	"context"
	"errors"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// wlRepo is an in-memory watchlist.Repository for query tests.
type wlRepo struct {
	items   map[string]*watchlist.Watchlist
	listErr error
}

func (r *wlRepo) Save(_ context.Context, w *watchlist.Watchlist) error {
	r.items[w.ID().String()] = w
	return nil
}
func (r *wlRepo) FindByID(_ context.Context, id watchlist.ID) (*watchlist.Watchlist, error) {
	w, ok := r.items[id.String()]
	if !ok {
		return nil, watchlist.ErrNotFound
	}
	return w, nil
}
func (r *wlRepo) List(context.Context) ([]*watchlist.Watchlist, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]*watchlist.Watchlist, 0, len(r.items))
	for _, w := range r.items {
		out = append(out, w)
	}
	return out, nil
}
func (r *wlRepo) Delete(_ context.Context, id watchlist.ID) error {
	delete(r.items, id.String())
	return nil
}

// wlProvider returns quotes keyed by symbol, or a per-symbol error.
type wlProvider struct {
	quotes map[string]marketdata.Quote
	errs   map[string]error
}

func (wlProvider) Name() string               { return "fake" }
func (wlProvider) Ping(context.Context) error { return nil }
func (p wlProvider) GetQuote(_ context.Context, t marketdata.Ticker) (marketdata.Quote, error) {
	if e, ok := p.errs[t.String()]; ok {
		return marketdata.Quote{}, e
	}
	q, ok := p.quotes[t.String()]
	if !ok {
		return marketdata.Quote{}, marketdata.ErrSymbolNotFound
	}
	return q, nil
}

func wlTicker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", s, err)
	}
	return tk
}

func seededRepo(t *testing.T) *wlRepo {
	t.Helper()
	id, _ := watchlist.NewID("wl-1")
	w := watchlist.Reconstitute(id, "Tech", []marketdata.Ticker{
		wlTicker(t, "AAPL"), wlTicker(t, "MSFT"), wlTicker(t, "ZZZZ"),
	})
	return &wlRepo{items: map[string]*watchlist.Watchlist{"wl-1": w}}
}

func TestListWatchlistsHandler(t *testing.T) {
	repo := seededRepo(t)
	h := NewListWatchlistsHandler(repo)

	got, err := h.Handle(context.Background(), ListWatchlists{})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(got) != 1 || got[0].ID != "wl-1" || got[0].Name != "Tech" || got[0].Count != 3 {
		t.Errorf("summary = %+v, want {wl-1 Tech 3}", got)
	}
}

func TestGetWatchlistHandler(t *testing.T) {
	repo := seededRepo(t)
	at := time.Date(2026, 7, 1, 18, 0, 0, 0, time.UTC)
	prov := wlProvider{
		quotes: map[string]marketdata.Quote{
			"AAPL": marketdata.NewQuote(wlTicker(t, "AAPL"), marketdata.NewMoneyFromFloat(150), marketdata.NewMoneyFromFloat(148), 1000, at),
			"MSFT": marketdata.NewQuote(wlTicker(t, "MSFT"), marketdata.NewMoneyFromFloat(400), marketdata.NewMoneyFromFloat(410), 2000, at),
		},
		errs: map[string]error{"ZZZZ": marketdata.ErrSymbolNotFound},
	}
	h := NewGetWatchlistHandler(repo, prov)

	got, err := h.Handle(context.Background(), GetWatchlist{ID: "wl-1"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if got.Name != "Tech" || len(got.Items) != 3 {
		t.Fatalf("view = %+v, want 3 items", got)
	}
	// Order preserved: AAPL, MSFT, ZZZZ.
	if got.Items[0].Symbol != "AAPL" || !got.Items[0].QuoteOK || got.Items[0].Last != 150 {
		t.Errorf("item[0] = %+v", got.Items[0])
	}
	if got.Items[1].Symbol != "MSFT" || got.Items[1].Change != -10 {
		t.Errorf("item[1] = %+v (change should be -10)", got.Items[1])
	}
	// Bad symbol degrades gracefully rather than failing the whole grid.
	if got.Items[2].Symbol != "ZZZZ" || got.Items[2].QuoteOK {
		t.Errorf("item[2] = %+v, want ZZZZ with QuoteOK=false", got.Items[2])
	}
}

func TestGetWatchlistHandlerNotFound(t *testing.T) {
	h := NewGetWatchlistHandler(&wlRepo{items: map[string]*watchlist.Watchlist{}}, wlProvider{})
	_, err := h.Handle(context.Background(), GetWatchlist{ID: "missing"})
	if !errors.Is(err, watchlist.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetWatchlistHandlerInvalidID(t *testing.T) {
	h := NewGetWatchlistHandler(&wlRepo{items: map[string]*watchlist.Watchlist{}}, wlProvider{})
	_, err := h.Handle(context.Background(), GetWatchlist{ID: "  "})
	if !errors.Is(err, watchlist.ErrEmptyID) {
		t.Errorf("err = %v, want ErrEmptyID", err)
	}
}
