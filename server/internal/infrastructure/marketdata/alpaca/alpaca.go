// Package alpaca is the Alpaca market-data adapter. It implements the
// domain/marketdata.Provider port using Alpaca's free Market Data API (IEX feed).
// Domain and application code depend only on the port, never on this package.
package alpaca

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

// DefaultDataBaseURL is Alpaca's market-data REST host.
const DefaultDataBaseURL = "https://data.alpaca.markets"

// Provider is the Alpaca adapter.
type Provider struct {
	baseURL string
	keyID   string
	secret  string
	http    *http.Client
}

// compile-time assertion that the adapter satisfies the domain port.
var _ marketdata.Provider = (*Provider)(nil)

// Option configures the Provider.
type Option func(*Provider)

// WithBaseURL overrides the data API host (used in tests).
func WithBaseURL(url string) Option { return func(p *Provider) { p.baseURL = url } }

// WithHTTPClient overrides the HTTP client.
func WithHTTPClient(c *http.Client) Option { return func(p *Provider) { p.http = c } }

// New constructs an Alpaca provider with the given API credentials.
func New(keyID, secret string, opts ...Option) *Provider {
	p := &Provider{
		baseURL: DefaultDataBaseURL,
		keyID:   keyID,
		secret:  secret,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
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
	req.Header.Set("APCA-API-KEY-ID", p.keyID)
	req.Header.Set("APCA-API-SECRET-KEY", p.secret)
	req.Header.Set("Accept", "application/json")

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
