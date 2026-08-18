// Package finnhub is the Finnhub fundamentals adapter. It implements the
// domain/valuation.FundamentalsProvider port using Finnhub's free basic
// financials endpoint. Domain and application code depend only on the port,
// never on this package.
package finnhub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
)

// DefaultBaseURL is Finnhub's REST host.
const DefaultBaseURL = "https://finnhub.io"

// Provider is the Finnhub adapter.
type Provider struct {
	baseURL string
	apiKey  string
	http    *http.Client
	now     func() time.Time
}

// compile-time assertion that the adapter satisfies the domain port.
var _ valuation.FundamentalsProvider = (*Provider)(nil)

// Option configures the Provider.
type Option func(*Provider)

// WithBaseURL overrides the API host (used in tests).
func WithBaseURL(url string) Option { return func(p *Provider) { p.baseURL = url } }

// WithHTTPClient overrides the HTTP client.
func WithHTTPClient(c *http.Client) Option { return func(p *Provider) { p.http = c } }

// WithClock overrides the time source used to stamp AsOf (used in tests).
func WithClock(now func() time.Time) Option { return func(p *Provider) { p.now = now } }

// New constructs a Finnhub provider with the given API key.
func New(apiKey string, opts ...Option) *Provider {
	p := &Provider{
		baseURL: DefaultBaseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 10 * time.Second},
		now:     time.Now,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Name identifies this adapter.
func (p *Provider) Name() string { return "finnhub" }

// metricResponse models the subset of Finnhub's basic-financials payload we
// use. The metric object is a flat map of named figures; values are numbers or
// null, and which keys are present varies by company, so we decode loosely and
// pick fields with fallbacks. See https://finnhub.io/docs/api/company-basic-financials
type metricResponse struct {
	Metric map[string]any `json:"metric"`
}

// GetFundamentals fetches Finnhub's basic financials for a ticker and maps the
// per-share figures the valuation models need. Missing figures map to zero and
// the domain skips the models that need them.
func (p *Provider) GetFundamentals(ctx context.Context, t marketdata.Ticker) (valuation.Fundamentals, error) {
	q := url.Values{}
	q.Set("symbol", t.String())
	q.Set("metric", "all")

	reqURL := fmt.Sprintf("%s/api/v1/stock/metric?%s", p.baseURL, q.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return valuation.Fundamentals{}, fmt.Errorf("finnhub: build metric request: %w", err)
	}
	// Key goes in a header, not the URL, so it never lands in logs.
	req.Header.Set("X-Finnhub-Token", p.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := p.http.Do(req)
	if err != nil {
		return valuation.Fundamentals{}, fmt.Errorf("finnhub: request metric: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// fall through
	case http.StatusTooManyRequests:
		return valuation.Fundamentals{}, marketdata.ErrRateLimited
	case http.StatusUnauthorized, http.StatusForbidden:
		return valuation.Fundamentals{}, fmt.Errorf("finnhub: rejected API key (status %d)", resp.StatusCode)
	default:
		return valuation.Fundamentals{}, fmt.Errorf("finnhub: metric returned status %d", resp.StatusCode)
	}

	var payload metricResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return valuation.Fundamentals{}, fmt.Errorf("finnhub: decode metric: %w", err)
	}

	// Finnhub returns 200 with an empty metric object for unknown symbols.
	if len(payload.Metric) == 0 {
		return valuation.Fundamentals{}, marketdata.ErrSymbolNotFound
	}

	return valuation.Fundamentals{
		Ticker: t,
		EPS: marketdata.NewMoneyFromFloat(
			metric(payload.Metric, "epsTTM", "epsBasicExclExtraItemsTTM", "epsInclExtraItemsTTM")),
		BookValuePerShare: marketdata.NewMoneyFromFloat(
			metric(payload.Metric, "bookValuePerShareQuarterly", "bookValuePerShareAnnual")),
		FreeCashFlowPerShare: marketdata.NewMoneyFromFloat(
			metric(payload.Metric, "freeCashFlowPerShareTTM", "cashFlowPerShareTTM")),
		EPSGrowth5Y: metric(payload.Metric, "epsGrowth5Y", "epsGrowth3Y"),
		AsOf:        p.now().UTC(),
	}, nil
}

// metric returns the first key present in m with a numeric value, or zero when
// none is. Fallback keys cover companies where Finnhub reports a figure under
// an alternative name.
func metric(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok {
			return v
		}
	}
	return 0
}
