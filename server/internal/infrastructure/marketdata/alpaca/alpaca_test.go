package alpaca

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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
		name   string
		status int
		body   string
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

const assetsBody = `[
	{"symbol": "AAPL", "name": "Apple Inc.", "exchange": "NASDAQ", "tradable": true},
	{"symbol": "AA",   "name": "Alcoa Corporation", "exchange": "NYSE", "tradable": true},
	{"symbol": "AABB", "name": "Asia Broadband Inc.", "exchange": "OTC", "tradable": true},
	{"symbol": "NODATA", "name": "Non Tradable Co.", "exchange": "NYSE", "tradable": false}
]`

func TestSearchInstruments(t *testing.T) {
	var calls atomic.Int32
	var gotPath, gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		gotPath = r.URL.Path
		gotKey = r.Header.Get("APCA-API-KEY-ID")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(assetsBody))
	}))
	defer srv.Close()

	p := New("mykey", "mysecret", WithTradingBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	got, err := p.SearchInstruments(context.Background(), "aa", 10)
	if err != nil {
		t.Fatalf("SearchInstruments: %v", err)
	}

	if gotPath != "/v2/assets" {
		t.Errorf("request path = %q, want /v2/assets", gotPath)
	}
	if gotKey != "mykey" {
		t.Errorf("auth key = %q, want mykey", gotKey)
	}

	// Non-tradable NODATA is dropped; AA (exact) ranks before AABB/AAPL (prefix).
	want := []string{"AA", "AABB", "AAPL"}
	if len(got) != len(want) {
		t.Fatalf("got %d results %v, want %d", len(got), symbols(got), len(want))
	}
	for i, w := range want {
		if got[i].Ticker().String() != w {
			t.Errorf("result[%d] = %q, want %q (order %v)", i, got[i].Ticker().String(), w, symbols(got))
		}
	}
}

func TestSearchInstrumentsCachesCatalog(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(assetsBody))
	}))
	defer srv.Close()

	p := New("k", "s", WithTradingBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	for i := 0; i < 3; i++ {
		if _, err := p.SearchInstruments(context.Background(), "aapl", 5); err != nil {
			t.Fatalf("SearchInstruments #%d: %v", i, err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("fetched catalog %d times, want 1 (cached)", n)
	}
}

func TestSearchInstrumentsLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(assetsBody))
	}))
	defer srv.Close()

	p := New("k", "s", WithTradingBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	got, err := p.SearchInstruments(context.Background(), "aa", 2)
	if err != nil {
		t.Fatalf("SearchInstruments: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d results, want 2 (limited)", len(got))
	}
}

func TestGetQuoteRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	tkr, _ := marketdata.NewTicker("AAPL")

	_, err := p.GetQuote(context.Background(), tkr)
	if !errors.Is(err, marketdata.ErrRateLimited) {
		t.Errorf("err = %v, want ErrRateLimited", err)
	}
}

func TestSearchInstrumentsRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	p := New("k", "s", WithTradingBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if _, err := p.SearchInstruments(context.Background(), "aapl", 5); !errors.Is(err, marketdata.ErrRateLimited) {
		t.Errorf("err = %v, want ErrRateLimited", err)
	}
}

func TestSearchInstrumentsServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := New("k", "s", WithTradingBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if _, err := p.SearchInstruments(context.Background(), "aapl", 5); err == nil {
		t.Error("expected error on 500, got nil")
	}
}

func TestGetBars(t *testing.T) {
	const body = `{
		"bars": [
			{"t":"2026-07-01T00:00:00Z","o":100.1,"h":101.5,"l":99.75,"c":101.0,"v":250000},
			{"t":"2026-07-02T00:00:00Z","o":101.0,"h":103.0,"l":100.5,"c":102.5,"v":310000}
		],
		"symbol":"AAPL",
		"next_page_token": null
	}`

	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	tkr, _ := marketdata.NewTicker("AAPL")
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)

	bars, err := p.GetBars(context.Background(), tkr, marketdata.Interval1Day, start, end)
	if err != nil {
		t.Fatalf("GetBars: %v", err)
	}

	if gotPath != "/v2/stocks/AAPL/bars" {
		t.Errorf("request path = %q", gotPath)
	}
	for _, want := range []string{"timeframe=1Day", "feed=iex", "start=2026-07-01", "limit=10000"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q missing %q", gotQuery, want)
		}
	}
	if len(bars) != 2 {
		t.Fatalf("got %d bars, want 2", len(bars))
	}
	if bars[0].Close.String() != "101.00" || bars[0].Volume != 250000 {
		t.Errorf("bar[0] = %+v", bars[0])
	}
	if !bars[1].Time.Equal(time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("bar[1].Time = %v", bars[1].Time)
	}
}

func TestGetBarsErrors(t *testing.T) {
	tkr, _ := marketdata.NewTicker("AAPL")
	start := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)

	t.Run("unsupported interval", func(t *testing.T) {
		p := New("k", "s")
		if _, err := p.GetBars(context.Background(), tkr, marketdata.BarInterval("1min"), start, end); err == nil {
			t.Error("expected error for unsupported interval, got nil")
		}
	})

	t.Run("404 -> ErrSymbolNotFound", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
		if _, err := p.GetBars(context.Background(), tkr, marketdata.Interval1Day, start, end); !errors.Is(err, marketdata.ErrSymbolNotFound) {
			t.Errorf("err = %v, want ErrSymbolNotFound", err)
		}
	})

	t.Run("429 -> ErrRateLimited", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()
		p := New("k", "s", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
		if _, err := p.GetBars(context.Background(), tkr, marketdata.Interval1Day, start, end); !errors.Is(err, marketdata.ErrRateLimited) {
			t.Errorf("err = %v, want ErrRateLimited", err)
		}
	})
}

func symbols(insts []marketdata.Instrument) []string {
	out := make([]string, len(insts))
	for i, in := range insts {
		out[i] = in.Ticker().String()
	}
	return out
}
