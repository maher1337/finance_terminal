// Package alpaca is the Alpaca market-data adapter. It implements the
// domain/marketdata.Provider port using Alpaca's free Market Data API (IEX feed).
// Domain and application code depend only on the port, never on this package.
package alpaca

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

const (
	// DefaultDataBaseURL is Alpaca's market-data REST host (quotes, bars).
	DefaultDataBaseURL = "https://data.alpaca.markets"
	// DefaultTradingBaseURL is Alpaca's trading REST host. The asset/reference
	// catalog used for symbol search lives here, not on the data host.
	DefaultTradingBaseURL = "https://api.alpaca.markets"
	// defaultAssetTTL is how long a fetched asset catalog is reused before a
	// refresh. The list changes rarely (new listings/delistings), so caching it
	// avoids re-fetching thousands of assets on every keystroke.
	defaultAssetTTL = time.Hour
)

// Provider is the Alpaca adapter.
type Provider struct {
	baseURL        string
	tradingBaseURL string
	keyID          string
	secret         string
	http           *http.Client

	// asset catalog cache, guarded by assetsMu. Populated lazily on first
	// search and refreshed when older than assetTTL.
	assetTTL      time.Duration
	assetsMu      sync.Mutex
	assets        []marketdata.Instrument
	assetsFetched time.Time
}

// compile-time assertions that the adapter satisfies the domain ports.
var (
	_ marketdata.Provider           = (*Provider)(nil)
	_ marketdata.InstrumentSearcher = (*Provider)(nil)
	_ marketdata.BarProvider        = (*Provider)(nil)
)

// Option configures the Provider.
type Option func(*Provider)

// WithBaseURL overrides the data API host (used in tests).
func WithBaseURL(url string) Option { return func(p *Provider) { p.baseURL = url } }

// WithTradingBaseURL overrides the trading API host, source of the asset
// catalog (used in tests).
func WithTradingBaseURL(url string) Option {
	return func(p *Provider) { p.tradingBaseURL = url }
}

// WithAssetTTL overrides how long the asset catalog is cached.
func WithAssetTTL(d time.Duration) Option { return func(p *Provider) { p.assetTTL = d } }

// WithHTTPClient overrides the HTTP client.
func WithHTTPClient(c *http.Client) Option { return func(p *Provider) { p.http = c } }

// New constructs an Alpaca provider with the given API credentials.
func New(keyID, secret string, opts ...Option) *Provider {
	p := &Provider{
		baseURL:        DefaultDataBaseURL,
		tradingBaseURL: DefaultTradingBaseURL,
		keyID:          keyID,
		secret:         secret,
		http:           &http.Client{Timeout: 10 * time.Second},
		assetTTL:       defaultAssetTTL,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// setAuth applies Alpaca's API-key headers, shared by all requests.
func (p *Provider) setAuth(req *http.Request) {
	req.Header.Set("APCA-API-KEY-ID", p.keyID)
	req.Header.Set("APCA-API-SECRET-KEY", p.secret)
	req.Header.Set("Accept", "application/json")
}

// Name identifies this adapter.
func (p *Provider) Name() string { return "alpaca" }

// Ping verifies the adapter is usable. With no network call available cheaply,
// it confirms credentials are configured.
func (p *Provider) Ping(_ context.Context) error {
	if p.keyID == "" || p.secret == "" {
		return fmt.Errorf("alpaca: missing API credentials")
	}
	return nil
}

// snapshotResponse models the subset of Alpaca's snapshot payload we use.
// See https://docs.alpaca.markets/reference/stocksnapshotsingle
type snapshotResponse struct {
	LatestTrade *struct {
		Price     float64   `json:"p"`
		Timestamp time.Time `json:"t"`
	} `json:"latestTrade"`
	DailyBar *struct {
		Volume int64 `json:"v"`
	} `json:"dailyBar"`
	PrevDailyBar *struct {
		Close float64 `json:"c"`
	} `json:"prevDailyBar"`
}

// GetQuote fetches the latest snapshot for a ticker and maps it to a domain Quote.
func (p *Provider) GetQuote(ctx context.Context, t marketdata.Ticker) (marketdata.Quote, error) {
	url := fmt.Sprintf("%s/v2/stocks/%s/snapshot", p.baseURL, t.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return marketdata.Quote{}, fmt.Errorf("alpaca: build request: %w", err)
	}
	p.setAuth(req)

	resp, err := p.http.Do(req)
	if err != nil {
		return marketdata.Quote{}, fmt.Errorf("alpaca: request snapshot: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// fall through
	case http.StatusNotFound:
		return marketdata.Quote{}, marketdata.ErrSymbolNotFound
	case http.StatusTooManyRequests:
		return marketdata.Quote{}, marketdata.ErrRateLimited
	default:
		return marketdata.Quote{}, fmt.Errorf("alpaca: snapshot returned status %d", resp.StatusCode)
	}

	var snap snapshotResponse
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return marketdata.Quote{}, fmt.Errorf("alpaca: decode snapshot: %w", err)
	}

	// Alpaca returns 200 with empty/null fields for unknown symbols.
	if snap.LatestTrade == nil {
		return marketdata.Quote{}, marketdata.ErrSymbolNotFound
	}

	last := marketdata.NewMoneyFromFloat(snap.LatestTrade.Price)
	var prevClose marketdata.Money
	if snap.PrevDailyBar != nil {
		prevClose = marketdata.NewMoneyFromFloat(snap.PrevDailyBar.Close)
	}
	var volume int64
	if snap.DailyBar != nil {
		volume = snap.DailyBar.Volume
	}

	return marketdata.NewQuote(t, last, prevClose, volume, snap.LatestTrade.Timestamp), nil
}

// barsResponse models Alpaca's historical-bars payload.
// See https://docs.alpaca.markets/reference/stockbars
type barsResponse struct {
	Bars []struct {
		Time   time.Time `json:"t"`
		Open   float64   `json:"o"`
		High   float64   `json:"h"`
		Low    float64   `json:"l"`
		Close  float64   `json:"c"`
		Volume int64     `json:"v"`
	} `json:"bars"`
	NextPageToken *string `json:"next_page_token"`
}

// alpacaTimeframe maps a domain BarInterval to Alpaca's timeframe token.
func alpacaTimeframe(i marketdata.BarInterval) (string, bool) {
	switch i {
	case marketdata.Interval5Min:
		return "5Min", true
	case marketdata.Interval30Min:
		return "30Min", true
	case marketdata.Interval1Hour:
		return "1Hour", true
	case marketdata.Interval1Day:
		return "1Day", true
	case marketdata.Interval1Week:
		return "1Week", true
	default:
		return "", false
	}
}

// GetBars fetches historical OHLCV bars for a ticker over [start, end) at the
// given interval, mapping Alpaca's payload to domain Bars in ascending time
// order. The free tier is limited to the IEX feed. Our range presets fit within
// a single page (limit 10000), so pagination is not yet followed.
func (p *Provider) GetBars(ctx context.Context, t marketdata.Ticker, interval marketdata.BarInterval, start, end time.Time) ([]marketdata.Bar, error) {
	timeframe, ok := alpacaTimeframe(interval)
	if !ok {
		return nil, fmt.Errorf("alpaca: unsupported bar interval %q", interval)
	}

	q := url.Values{}
	q.Set("timeframe", timeframe)
	q.Set("start", start.UTC().Format(time.RFC3339))
	q.Set("end", end.UTC().Format(time.RFC3339))
	q.Set("limit", "10000")
	q.Set("adjustment", "split")
	q.Set("feed", "iex")

	reqURL := fmt.Sprintf("%s/v2/stocks/%s/bars?%s", p.baseURL, t.String(), q.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("alpaca: build bars request: %w", err)
	}
	p.setAuth(req)

	resp, err := p.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("alpaca: request bars: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// fall through
	case http.StatusNotFound:
		return nil, marketdata.ErrSymbolNotFound
	case http.StatusTooManyRequests:
		return nil, marketdata.ErrRateLimited
	default:
		return nil, fmt.Errorf("alpaca: bars returned status %d", resp.StatusCode)
	}

	var payload barsResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("alpaca: decode bars: %w", err)
	}

	bars := make([]marketdata.Bar, 0, len(payload.Bars))
	for _, b := range payload.Bars {
		bars = append(bars, marketdata.NewBar(
			b.Time,
			marketdata.NewMoneyFromFloat(b.Open),
			marketdata.NewMoneyFromFloat(b.High),
			marketdata.NewMoneyFromFloat(b.Low),
			marketdata.NewMoneyFromFloat(b.Close),
			b.Volume,
		))
	}
	return bars, nil
}

// assetResponse models the subset of an Alpaca asset we use.
// See https://docs.alpaca.markets/reference/get-v2-assets
type assetResponse struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
	Tradable bool   `json:"tradable"`
}

// SearchInstruments matches query against the (cached) active US-equity catalog
// by symbol or name, best match first, capped at limit. Alpaca's asset endpoint
// has no server-side query, so we fetch the catalog once, cache it, and filter
// locally.
func (p *Provider) SearchInstruments(ctx context.Context, query string, limit int) ([]marketdata.Instrument, error) {
	q := strings.ToUpper(strings.TrimSpace(query))
	if q == "" || limit <= 0 {
		return nil, nil
	}

	assets, err := p.loadAssets(ctx)
	if err != nil {
		return nil, err
	}

	type scored struct {
		inst marketdata.Instrument
		rank int
	}
	var matches []scored
	for _, a := range assets {
		if rank, ok := scoreMatch(a.Ticker().String(), a.Name(), q); ok {
			matches = append(matches, scored{a, rank})
		}
	}

	// Best rank first; ties broken by symbol for a stable, deterministic order.
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].rank != matches[j].rank {
			return matches[i].rank < matches[j].rank
		}
		return matches[i].inst.Ticker().String() < matches[j].inst.Ticker().String()
	})

	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]marketdata.Instrument, len(matches))
	for i, m := range matches {
		out[i] = m.inst
	}
	return out, nil
}

// loadAssets returns the asset catalog, fetching it when the cache is empty or
// stale. On a refresh failure it serves a previously cached (stale) copy rather
// than failing the search. The lock is held across the fetch so concurrent
// searches share a single refresh instead of stampeding the API.
func (p *Provider) loadAssets(ctx context.Context) ([]marketdata.Instrument, error) {
	p.assetsMu.Lock()
	defer p.assetsMu.Unlock()

	if p.assets != nil && time.Since(p.assetsFetched) < p.assetTTL {
		return p.assets, nil
	}

	assets, err := p.fetchAssets(ctx)
	if err != nil {
		if p.assets != nil {
			return p.assets, nil // serve stale rather than fail
		}
		return nil, err
	}
	p.assets = assets
	p.assetsFetched = time.Now()
	return assets, nil
}

// fetchAssets pulls the active US-equity catalog from the trading API and maps
// it to domain Instruments, skipping non-tradable or invalid-symbol entries.
func (p *Provider) fetchAssets(ctx context.Context) ([]marketdata.Instrument, error) {
	url := fmt.Sprintf("%s/v2/assets?status=active&asset_class=us_equity", p.tradingBaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("alpaca: build assets request: %w", err)
	}
	p.setAuth(req)

	resp, err := p.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("alpaca: request assets: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, marketdata.ErrRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("alpaca: assets returned status %d", resp.StatusCode)
	}

	var raw []assetResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("alpaca: decode assets: %w", err)
	}

	out := make([]marketdata.Instrument, 0, len(raw))
	for _, a := range raw {
		if !a.Tradable {
			continue
		}
		tk, err := marketdata.NewTicker(a.Symbol)
		if err != nil {
			continue // skip symbols the domain can't represent (e.g. too long)
		}
		out = append(out, marketdata.NewInstrument(tk, a.Name, a.Exchange))
	}
	return out, nil
}

// scoreMatch ranks how well an instrument matches an upper-cased query: 0 exact
// symbol, 1 symbol prefix, 2 name substring, 3 symbol substring. Returns false
// when there is no match at all. Lower is better.
func scoreMatch(symbol, name, upperQuery string) (int, bool) {
	switch {
	case symbol == upperQuery:
		return 0, true
	case strings.HasPrefix(symbol, upperQuery):
		return 1, true
	case strings.Contains(strings.ToUpper(name), upperQuery):
		return 2, true
	case strings.Contains(symbol, upperQuery):
		return 3, true
	default:
		return 0, false
	}
}
