package queries

import (
	"context"
	"fmt"
	"strings"

	"finance-terminal/server/internal/domain/marketdata"
)

// Result-count bounds for instrument search. A too-large limit would let the UI
// hammer the provider and flood the dropdown; a zero/negative limit falls back
// to the default.
const (
	DefaultSearchLimit = 10
	MaxSearchLimit     = 50
)

// SearchInstruments asks for instruments matching a free-text query (symbol or
// company name). Limit caps the result count; out-of-range values are clamped
// by the handler.
type SearchInstruments struct {
	Query string
	Limit int
}

// InstrumentResult is the read model for one search hit, shaped for the UI.
type InstrumentResult struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
}

// SearchInstrumentsHandler implements
// application.QueryHandler[SearchInstruments, []InstrumentResult].
type SearchInstrumentsHandler struct {
	searcher marketdata.InstrumentSearcher
}

// NewSearchInstrumentsHandler wires the handler with an instrument-search port.
func NewSearchInstrumentsHandler(s marketdata.InstrumentSearcher) SearchInstrumentsHandler {
	return SearchInstrumentsHandler{searcher: s}
}

// Handle normalizes the query and limit, delegates to the search port, and maps
// the domain instruments to UI read models. A blank query returns no results
// (not an error), so the UI can safely call it on every keystroke.
func (h SearchInstrumentsHandler) Handle(ctx context.Context, q SearchInstruments) ([]InstrumentResult, error) {
	query := strings.TrimSpace(q.Query)
	if query == "" {
		return []InstrumentResult{}, nil
	}

	limit := q.Limit
	if limit <= 0 {
		limit = DefaultSearchLimit
	}
	if limit > MaxSearchLimit {
		limit = MaxSearchLimit
	}

	instruments, err := h.searcher.SearchInstruments(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search instruments %q: %w", query, err)
	}

	results := make([]InstrumentResult, 0, len(instruments))
	for _, inst := range instruments {
		results = append(results, InstrumentResult{
			Symbol:   inst.Ticker().String(),
			Name:     inst.Name(),
			Exchange: inst.Exchange(),
		})
	}
	return results, nil
}
