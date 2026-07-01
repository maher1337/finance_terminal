package alpaca

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"finance-terminal/server/internal/domain/marketdata"
)

func TestPing(t *testing.T) {
	if err := New("key", "secret").Ping(context.Background()); err != nil {
		t.Errorf("Ping with creds: %v", err)
	}
	if err := New("", "").Ping(context.Background()); err == nil {
		t.Error("Ping without creds: want error, got nil")
	}
}

func TestGetQuote(t *testing.T) {
	const body = `{
		"latestTrade": {"p": 150.25, "t": "2026-06-30T18:00:00Z"},
		"dailyBar": {"v": 1234567},
		"prevDailyBar": {"c": 148.00}
	}`

	var gotPath, gotKey, gotSecret string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.Header.Get("APCA-API-KEY-ID")
		gotSecret = r.Header.Get("APCA-API-SECRET-KEY")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := New("mykey", "mysecret", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	tkr, _ := marketdata.NewTicker("AAPL")

	q, err := p.GetQuote(context.Background(), tkr)
	if err != nil {
		t.Fatalf("GetQuote: %v", err)
	}

	if gotPath != "/v2/stocks/AAPL/snapshot" {
		t.Errorf("request path = %q", gotPath)
	}
	if gotKey != "mykey" || gotSecret != "mysecret" {
		t.Errorf("auth headers = %q/%q", gotKey, gotSecret)
	}
	if q.Last.String() != "150.25" {
		t.Errorf("Last = %q, want 150.25", q.Last.String())
	}
	if q.Change.String() != "2.25" {
		t.Errorf("Change = %q, want 2.25", q.Change.String())
	}
	if q.Volume != 1234567 {
		t.Errorf("Volume = %d, want 1234567", q.Volume)
	}
	if q.Time.IsZero() {
		t.Error("Time is zero, want parsed timestamp")
	}
}

func TestGetQuoteSymbolNotFound(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
	}{
		{name: "404 status", status: http.StatusNotFound, body: `{}`},
		{name: "200 with null trade", status: http.StatusOK, body: `{"latestTrade": null}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
			tkr, _ := marketdata.NewTicker("ZZZZ")

			_, err := p.GetQuote(context.Background(), tkr)
			if !errors.Is(err, marketdata.ErrSymbolNotFound) {
				t.Errorf("err = %v, want ErrSymbolNotFound", err)
			}
		})
	}
}

func TestGetQuoteServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	tkr, _ := marketdata.NewTicker("AAPL")

	_, err := p.GetQuote(context.Background(), tkr)
	if err == nil || errors.Is(err, marketdata.ErrSymbolNotFound) {
		t.Errorf("err = %v, want a non-notfound error", err)
	}
}
