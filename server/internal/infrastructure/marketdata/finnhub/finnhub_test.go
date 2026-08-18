package finnhub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

func ticker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", s, err)
	}
	return tk
}

func TestGetFundamentals(t *testing.T) {
	var gotToken, gotSymbol, gotMetric string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("X-Finnhub-Token")
		gotSymbol = r.URL.Query().Get("symbol")
		gotMetric = r.URL.Query().Get("metric")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"symbol": "AAPL",
			"metric": {
				"epsTTM": 6.42,
				"bookValuePerShareQuarterly": 4.38,
				"freeCashFlowPerShareTTM": 6.9,
				"epsGrowth5Y": 8.1,
				"someNullMetric": null
			}
		}`))
	}))
	defer srv.Close()

	at := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	p := New("test-key", WithBaseURL(srv.URL), WithClock(func() time.Time { return at }))

	f, err := p.GetFundamentals(context.Background(), ticker(t, "AAPL"))
	if err != nil {
		t.Fatalf("GetFundamentals: %v", err)
	}
	if gotToken != "test-key" {
		t.Errorf("token header = %q, want test-key", gotToken)
	}
	if gotSymbol != "AAPL" || gotMetric != "all" {
		t.Errorf("query = symbol=%q metric=%q", gotSymbol, gotMetric)
	}
	if f.EPS.Float64() != 6.42 {
		t.Errorf("EPS = %v, want 6.42", f.EPS.Float64())
	}
	if f.BookValuePerShare.Float64() != 4.38 {
		t.Errorf("BVPS = %v, want 4.38", f.BookValuePerShare.Float64())
	}
	if f.FreeCashFlowPerShare.Float64() != 6.9 {
		t.Errorf("FCF/share = %v, want 6.9", f.FreeCashFlowPerShare.Float64())
	}
	if f.EPSGrowth5Y != 8.1 {
		t.Errorf("growth = %v, want 8.1", f.EPSGrowth5Y)
	}
	if !f.AsOf.Equal(at) {
		t.Errorf("AsOf = %v, want %v", f.AsOf, at)
	}
}

func TestGetFundamentalsFallbackKeys(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"metric": {
				"epsBasicExclExtraItemsTTM": 3.1,
				"bookValuePerShareAnnual": 12.5,
				"cashFlowPerShareTTM": 4.2,
				"epsGrowth3Y": 5.5
			}
		}`))
	}))
	defer srv.Close()

	p := New("k", WithBaseURL(srv.URL))
	f, err := p.GetFundamentals(context.Background(), ticker(t, "XYZ"))
	if err != nil {
		t.Fatalf("GetFundamentals: %v", err)
	}
	if f.EPS.Float64() != 3.1 {
		t.Errorf("EPS = %v, want 3.1 (fallback key)", f.EPS.Float64())
	}
	if f.BookValuePerShare.Float64() != 12.5 {
		t.Errorf("BVPS = %v, want 12.5 (fallback key)", f.BookValuePerShare.Float64())
	}
	if f.FreeCashFlowPerShare.Float64() != 4.2 {
		t.Errorf("FCF/share = %v, want 4.2 (fallback key)", f.FreeCashFlowPerShare.Float64())
	}
	if f.EPSGrowth5Y != 5.5 {
		t.Errorf("growth = %v, want 5.5 (fallback key)", f.EPSGrowth5Y)
	}
}

func TestGetFundamentalsMissingFiguresAreZero(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"metric": {"epsTTM": 2.0}}`))
	}))
	defer srv.Close()

	p := New("k", WithBaseURL(srv.URL))
	f, err := p.GetFundamentals(context.Background(), ticker(t, "XYZ"))
	if err != nil {
		t.Fatalf("GetFundamentals: %v", err)
	}
	if !f.BookValuePerShare.IsZero() || !f.FreeCashFlowPerShare.IsZero() || f.EPSGrowth5Y != 0 {
		t.Errorf("missing figures should be zero, got %+v", f)
	}
}

func TestGetFundamentalsErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error // nil means any non-nil error
	}{
		{
			name:    "empty metric means unknown symbol",
			status:  http.StatusOK,
			body:    `{"metric": {}}`,
			wantErr: marketdata.ErrSymbolNotFound,
		},
		{
			name:    "rate limited",
			status:  http.StatusTooManyRequests,
			wantErr: marketdata.ErrRateLimited,
		},
		{
			name:   "bad api key",
			status: http.StatusUnauthorized,
		},
		{
			name:   "server error",
			status: http.StatusInternalServerError,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			p := New("k", WithBaseURL(srv.URL))
			_, err := p.GetFundamentals(context.Background(), ticker(t, "XYZ"))
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
