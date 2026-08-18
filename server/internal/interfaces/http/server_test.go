package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"finance-terminal/server/internal/application/commands"
	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
	"finance-terminal/server/internal/infrastructure/memory"
)

// stubProvider implements domain/marketdata.Provider and InstrumentSearcher for
// HTTP-layer tests, with toggleable failures to exercise the degraded and error
// paths.
type stubProvider struct {
	name      string
	pingErr   error
	quote     marketdata.Quote
	quoteErr  error
	searchRes []marketdata.Instrument
	searchErr error
	barsRes   []marketdata.Bar
	barsErr   error
	fund      valuation.Fundamentals
	fundErr   error
}

func (s stubProvider) Name() string               { return s.name }
func (s stubProvider) Ping(context.Context) error { return s.pingErr }
func (s stubProvider) GetQuote(context.Context, marketdata.Ticker) (marketdata.Quote, error) {
	return s.quote, s.quoteErr
}
func (s stubProvider) SearchInstruments(context.Context, string, int) ([]marketdata.Instrument, error) {
	return s.searchRes, s.searchErr
}
func (s stubProvider) GetBars(context.Context, marketdata.Ticker, marketdata.BarInterval, time.Time, time.Time) ([]marketdata.Bar, error) {
	return s.barsRes, s.barsErr
}
func (s stubProvider) GetFundamentals(context.Context, marketdata.Ticker) (valuation.Fundamentals, error) {
	return s.fund, s.fundErr
}

func newTestServer(p stubProvider) *Server {
	return newTestServerWithWatchlists(p, memory.NewWatchlistRepo())
}

func newTestServerWithWatchlists(p stubProvider, repo *memory.WatchlistRepo) *Server {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(Deps{
		Log:            log,
		Ping:           queries.NewPingHandler(p),
		GetQuote:       queries.NewGetQuoteHandler(p),
		Search:         queries.NewSearchInstrumentsHandler(p),
		GetBars:        queries.NewGetBarsHandler(p),
		GetFairValue:   queries.NewGetFairValueHandler(p, p),
		Watchlists:     commands.NewWatchlistHandler(repo),
		ListWatchlists: queries.NewListWatchlistsHandler(repo),
		GetWatchlist:   queries.NewGetWatchlistHandler(repo, p),
	})
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(stubProvider{name: "stub"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want %q", body["status"], "ok")
	}
}

func TestPingEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		provider   stubProvider
		wantCode   int
		wantStatus string
	}{
		{
			name:       "healthy",
			provider:   stubProvider{name: "stub"},
			wantCode:   http.StatusOK,
			wantStatus: "ok",
		},
		{
			name:       "degraded",
			provider:   stubProvider{name: "stub", pingErr: errProviderDown},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "degraded",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(tc.provider)

			req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			var body queries.PingResult
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Status != tc.wantStatus {
				t.Errorf("result status = %q, want %q", body.Status, tc.wantStatus)
			}
			if body.Provider != "stub" {
				t.Errorf("provider = %q, want %q", body.Provider, "stub")
			}
		})
	}
}

func TestQuoteEndpoint(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	at := time.Date(2026, 6, 30, 18, 0, 0, 0, time.UTC)
	goodQuote := marketdata.NewQuote(tkr, marketdata.NewMoneyFromFloat(150.25), marketdata.NewMoneyFromFloat(148), 1000, at)

	tests := []struct {
		name     string
		path     string
		provider stubProvider
		wantCode int
	}{
		{
			name:     "valid quote",
			path:     "/api/quote/AAPL",
			provider: stubProvider{name: "stub", quote: goodQuote},
			wantCode: http.StatusOK,
		},
		{
			name:     "unknown symbol -> 404",
			path:     "/api/quote/ZZZZ",
			provider: stubProvider{name: "stub", quoteErr: marketdata.ErrSymbolNotFound},
			wantCode: http.StatusNotFound,
		},
		{
			name:     "invalid symbol -> 400",
			path:     "/api/quote/not_valid$",
			provider: stubProvider{name: "stub"},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "upstream failure -> 502",
			path:     "/api/quote/AAPL",
			provider: stubProvider{name: "stub", quoteErr: errProviderDown},
			wantCode: http.StatusBadGateway,
		},
		{
			name:     "rate limited -> 429",
			path:     "/api/quote/AAPL",
			provider: stubProvider{name: "stub", quoteErr: marketdata.ErrRateLimited},
			wantCode: http.StatusTooManyRequests,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(tc.provider)
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == http.StatusOK {
				var body queries.QuoteResult
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if body.Symbol != "AAPL" || body.Last != 150.25 {
					t.Errorf("body = %+v", body)
				}
			}
		})
	}
}

func TestFairValueEndpoint(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	at := time.Date(2026, 6, 30, 18, 0, 0, 0, time.UTC)
	goodQuote := marketdata.NewQuote(tkr, marketdata.NewMoneyFromFloat(150.25), marketdata.NewMoneyFromFloat(148), 1000, at)
	goodFund := valuation.Fundamentals{
		Ticker:               tkr,
		EPS:                  marketdata.NewMoneyFromFloat(6),
		BookValuePerShare:    marketdata.NewMoneyFromFloat(4),
		FreeCashFlowPerShare: marketdata.NewMoneyFromFloat(7),
		EPSGrowth5Y:          8,
		AsOf:                 at,
	}

	tests := []struct {
		name     string
		path     string
		provider stubProvider
		wantCode int
	}{
		{
			name:     "valid assessment",
			path:     "/api/fairvalue/AAPL",
			provider: stubProvider{name: "stub", quote: goodQuote, fund: goodFund},
			wantCode: http.StatusOK,
		},
		{
			name:     "unknown symbol -> 404",
			path:     "/api/fairvalue/ZZZZ",
			provider: stubProvider{name: "stub", fundErr: marketdata.ErrSymbolNotFound},
			wantCode: http.StatusNotFound,
		},
		{
			name:     "invalid symbol -> 400",
			path:     "/api/fairvalue/not_valid$",
			provider: stubProvider{name: "stub"},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "insufficient fundamentals -> 422",
			path:     "/api/fairvalue/AAPL",
			provider: stubProvider{name: "stub", quote: goodQuote},
			wantCode: http.StatusUnprocessableEntity,
		},
		{
			name:     "rate limited -> 429",
			path:     "/api/fairvalue/AAPL",
			provider: stubProvider{name: "stub", fundErr: marketdata.ErrRateLimited},
			wantCode: http.StatusTooManyRequests,
		},
		{
			name:     "upstream failure -> 502",
			path:     "/api/fairvalue/AAPL",
			provider: stubProvider{name: "stub", fundErr: errProviderDown},
			wantCode: http.StatusBadGateway,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(tc.provider)
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == http.StatusOK {
				var body queries.FairValueResult
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if body.Symbol != "AAPL" || len(body.Models) != 3 || body.Verdict == "" {
					t.Errorf("body = %+v", body)
				}
				if body.Source != "stub" {
					t.Errorf("Source = %q, want stub", body.Source)
				}
			}
		})
	}
}

func TestSearchEndpoint(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	inst := marketdata.NewInstrument(tkr, "Apple Inc.", "NASDAQ")

	t.Run("returns matches as JSON array", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub", searchRes: []marketdata.Instrument{inst}})
		req := httptest.NewRequest(http.MethodGet, "/api/search?q=aapl&limit=5", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		var body []queries.InstrumentResult
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body) != 1 || body[0].Symbol != "AAPL" || body[0].Name != "Apple Inc." {
			t.Errorf("body = %+v", body)
		}
	})

	t.Run("blank query returns empty array, not error", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub"})
		req := httptest.NewRequest(http.MethodGet, "/api/search?q=", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Body.String(); got != "[]\n" {
			t.Errorf("body = %q, want empty JSON array", got)
		}
	})

	t.Run("provider error -> 502", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub", searchErr: errProviderDown})
		req := httptest.NewRequest(http.MethodGet, "/api/search?q=aapl", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want 502", rec.Code)
		}
	})

	t.Run("rate limited -> 429", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub", searchErr: marketdata.ErrRateLimited})
		req := httptest.NewRequest(http.MethodGet, "/api/search?q=aapl", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusTooManyRequests {
			t.Errorf("status = %d, want 429", rec.Code)
		}
	})
}

func TestBarsEndpoint(t *testing.T) {
	at := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	bar := marketdata.NewBar(at, marketdata.NewMoneyFromFloat(100), marketdata.NewMoneyFromFloat(102),
		marketdata.NewMoneyFromFloat(99), marketdata.NewMoneyFromFloat(101), 1000)

	t.Run("returns the series", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub", barsRes: []marketdata.Bar{bar}})
		req := httptest.NewRequest(http.MethodGet, "/api/bars/AAPL?range=1M", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		var body queries.BarsResult
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Symbol != "AAPL" || body.Range != "1M" || body.Interval != "1d" {
			t.Errorf("meta = %+v", body)
		}
		if len(body.Bars) != 1 || body.Bars[0].Close != 101 {
			t.Errorf("bars = %+v", body.Bars)
		}
	})

	t.Run("defaults range to 1M when omitted", func(t *testing.T) {
		srv := newTestServer(stubProvider{name: "stub", barsRes: []marketdata.Bar{bar}})
		req := httptest.NewRequest(http.MethodGet, "/api/bars/AAPL", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		var body queries.BarsResult
		_ = json.NewDecoder(rec.Body).Decode(&body)
		if body.Range != "1M" {
			t.Errorf("range = %q, want default 1M", body.Range)
		}
	})

	tests := []struct {
		name     string
		path     string
		provider stubProvider
		wantCode int
	}{
		{"invalid range -> 400", "/api/bars/AAPL?range=10Y", stubProvider{name: "stub"}, http.StatusBadRequest},
		{"invalid symbol -> 400", "/api/bars/not_valid$?range=1M", stubProvider{name: "stub"}, http.StatusBadRequest},
		{"unknown symbol -> 404", "/api/bars/ZZZZ?range=1M", stubProvider{name: "stub", barsErr: marketdata.ErrSymbolNotFound}, http.StatusNotFound},
		{"rate limited -> 429", "/api/bars/AAPL?range=1M", stubProvider{name: "stub", barsErr: marketdata.ErrRateLimited}, http.StatusTooManyRequests},
		{"upstream failure -> 502", "/api/bars/AAPL?range=1M", stubProvider{name: "stub", barsErr: errProviderDown}, http.StatusBadGateway},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(tc.provider)
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
		})
	}
}

func do(t *testing.T, srv *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	return rec
}

func TestWatchlistFlow(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	at := time.Date(2026, 7, 1, 18, 0, 0, 0, time.UTC)
	quote := marketdata.NewQuote(tkr, marketdata.NewMoneyFromFloat(150.25), marketdata.NewMoneyFromFloat(148), 1000, at)
	srv := newTestServer(stubProvider{name: "stub", quote: quote})

	// Create.
	rec := do(t, srv, http.MethodPost, "/api/watchlists", `{"name":"Tech"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d (body %s)", rec.Code, rec.Body.String())
	}
	var created struct{ ID string }
	_ = json.NewDecoder(rec.Body).Decode(&created)
	if created.ID == "" {
		t.Fatal("create did not return an id")
	}
	base := "/api/watchlists/" + created.ID

	// List shows it.
	rec = do(t, srv, http.MethodGet, "/api/watchlists", "")
	var summaries []queries.WatchlistSummary
	_ = json.NewDecoder(rec.Body).Decode(&summaries)
	if len(summaries) != 1 || summaries[0].Name != "Tech" || summaries[0].Count != 0 {
		t.Fatalf("summaries = %+v", summaries)
	}

	// Add two instruments.
	if rec = do(t, srv, http.MethodPost, base+"/items", `{"symbol":"aapl"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("add status = %d (%s)", rec.Code, rec.Body.String())
	}
	if rec = do(t, srv, http.MethodPost, base+"/items", `{"symbol":"MSFT"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("add status = %d", rec.Code)
	}

	// Get with live quotes.
	rec = do(t, srv, http.MethodGet, base, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
	var view queries.WatchlistView
	_ = json.NewDecoder(rec.Body).Decode(&view)
	if view.Name != "Tech" || len(view.Items) != 2 {
		t.Fatalf("view = %+v", view)
	}
	if view.Items[0].Symbol != "AAPL" || !view.Items[0].QuoteOK || view.Items[0].Last != 150.25 {
		t.Errorf("item[0] = %+v", view.Items[0])
	}

	// Rename.
	if rec = do(t, srv, http.MethodPatch, base, `{"name":"Semis"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("rename status = %d", rec.Code)
	}

	// Remove one.
	if rec = do(t, srv, http.MethodDelete, base+"/items/AAPL", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("remove status = %d", rec.Code)
	}
	rec = do(t, srv, http.MethodGet, base, "")
	_ = json.NewDecoder(rec.Body).Decode(&view)
	if view.Name != "Semis" || len(view.Items) != 1 || view.Items[0].Symbol != "MSFT" {
		t.Errorf("after remove view = %+v", view)
	}

	// Delete.
	if rec = do(t, srv, http.MethodDelete, base, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", rec.Code)
	}
	if rec = do(t, srv, http.MethodGet, base, ""); rec.Code != http.StatusNotFound {
		t.Errorf("get after delete = %d, want 404", rec.Code)
	}
}

func TestWatchlistErrors(t *testing.T) {
	srv := newTestServer(stubProvider{name: "stub"})

	// Empty name -> 400.
	if rec := do(t, srv, http.MethodPost, "/api/watchlists", `{"name":"  "}`); rec.Code != http.StatusBadRequest {
		t.Errorf("empty name = %d, want 400", rec.Code)
	}
	// Malformed JSON -> 400.
	if rec := do(t, srv, http.MethodPost, "/api/watchlists", `{`); rec.Code != http.StatusBadRequest {
		t.Errorf("bad json = %d, want 400", rec.Code)
	}
	// Missing watchlist -> 404.
	if rec := do(t, srv, http.MethodGet, "/api/watchlists/nope", ""); rec.Code != http.StatusNotFound {
		t.Errorf("missing get = %d, want 404", rec.Code)
	}
	if rec := do(t, srv, http.MethodPost, "/api/watchlists/nope/items", `{"symbol":"AAPL"}`); rec.Code != http.StatusNotFound {
		t.Errorf("add to missing = %d, want 404", rec.Code)
	}

	// Create one, then exercise symbol errors.
	rec := do(t, srv, http.MethodPost, "/api/watchlists", `{"name":"Tech"}`)
	var created struct{ ID string }
	_ = json.NewDecoder(rec.Body).Decode(&created)
	base := "/api/watchlists/" + created.ID

	if rec := do(t, srv, http.MethodPost, base+"/items", `{"symbol":"not valid!"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid symbol = %d, want 400", rec.Code)
	}
	_ = do(t, srv, http.MethodPost, base+"/items", `{"symbol":"AAPL"}`)
	if rec := do(t, srv, http.MethodPost, base+"/items", `{"symbol":"AAPL"}`); rec.Code != http.StatusConflict {
		t.Errorf("duplicate symbol = %d, want 409", rec.Code)
	}
}

var errProviderDown = errTest("provider down")

type errTest string

func (e errTest) Error() string { return string(e) }
