package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
)

// stubProvider implements domain/marketdata.Provider for HTTP-layer tests,
// with toggleable failures to exercise the degraded and error paths.
type stubProvider struct {
	name     string
	pingErr  error
	quote    marketdata.Quote
	quoteErr error
}

func (s stubProvider) Name() string               { return s.name }
func (s stubProvider) Ping(context.Context) error { return s.pingErr }
func (s stubProvider) GetQuote(context.Context, marketdata.Ticker) (marketdata.Quote, error) {
	return s.quote, s.quoteErr
}

func newTestServer(p stubProvider) *Server {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(log, "", queries.NewPingHandler(p), queries.NewGetQuoteHandler(p))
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

var errProviderDown = errTest("provider down")

type errTest string

func (e errTest) Error() string { return string(e) }
