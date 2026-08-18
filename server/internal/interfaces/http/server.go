// Package http is the inbound HTTP interface: routing, middleware, handlers, and
// DTO serialization. It depends on the application layer (query/command handlers)
// and translates between HTTP and use cases. It contains no business logic.
package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"finance-terminal/server/internal/application/commands"
	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/valuation"
	"finance-terminal/server/internal/domain/watchlist"
	"finance-terminal/server/internal/platform/id"
)

// Deps are the handlers and settings the HTTP server needs, injected from the
// composition root. Grouping them in a struct keeps the constructor stable as
// the surface grows.
type Deps struct {
	Log            *slog.Logger
	AllowedOrigin  string
	Ping           queries.PingHandler
	GetQuote       queries.GetQuoteHandler
	Search         queries.SearchInstrumentsHandler
	GetBars        queries.GetBarsHandler
	GetFairValue   queries.GetFairValueHandler
	Watchlists     commands.WatchlistHandler
	ListWatchlists queries.ListWatchlistsHandler
	GetWatchlist   queries.GetWatchlistHandler
}

// Server wires routes to application handlers and exposes an http.Handler.
type Server struct {
	mux *http.ServeMux
	d   Deps
}

// NewServer builds the HTTP server from its dependencies.
func NewServer(d Deps) *Server {
	s := &Server{mux: http.NewServeMux(), d: d}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/ping", s.handlePing)
	s.mux.HandleFunc("GET /api/quote/{symbol}", s.handleQuote)
	s.mux.HandleFunc("GET /api/search", s.handleSearch)
	s.mux.HandleFunc("GET /api/bars/{symbol}", s.handleBars)
	s.mux.HandleFunc("GET /api/fairvalue/{symbol}", s.handleFairValue)

	// Watchlists (write path = commands; reads = queries).
	s.mux.HandleFunc("GET /api/watchlists", s.handleListWatchlists)
	s.mux.HandleFunc("POST /api/watchlists", s.handleCreateWatchlist)
	s.mux.HandleFunc("GET /api/watchlists/{id}", s.handleGetWatchlist)
	s.mux.HandleFunc("PATCH /api/watchlists/{id}", s.handleRenameWatchlist)
	s.mux.HandleFunc("DELETE /api/watchlists/{id}", s.handleDeleteWatchlist)
	s.mux.HandleFunc("POST /api/watchlists/{id}/items", s.handleAddInstrument)
	s.mux.HandleFunc("DELETE /api/watchlists/{id}/items/{symbol}", s.handleRemoveInstrument)
}

// Handler returns the fully-decorated http.Handler (routes + middleware).
func (s *Server) Handler() http.Handler {
	return s.withCORS(s.withLogging(s.mux))
}

// handleHealth is a liveness check that does not touch dependencies.
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handlePing runs the Ping query end-to-end (handler -> domain port -> adapter).
func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	result, err := s.d.Ping.Handle(r.Context(), queries.Ping{})
	if err != nil {
		s.d.Log.WarnContext(r.Context(), "ping degraded", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, result)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleQuote runs the GetQuote query for the {symbol} path value.
func (s *Server) handleQuote(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")

	result, err := s.d.GetQuote.Handle(r.Context(), queries.GetQuote{Symbol: symbol})
	if err != nil {
		switch {
		case errors.Is(err, marketdata.ErrSymbolNotFound):
			writeError(w, http.StatusNotFound, "symbol not found")
		case errors.Is(err, marketdata.ErrInvalidTicker), errors.Is(err, marketdata.ErrEmptyTicker):
			writeError(w, http.StatusBadRequest, "invalid symbol")
		case errors.Is(err, marketdata.ErrRateLimited):
			writeError(w, http.StatusTooManyRequests, "rate limited, slow down")
		default:
			s.d.Log.WarnContext(r.Context(), "get quote failed", "symbol", symbol, "error", err)
			writeError(w, http.StatusBadGateway, "upstream provider error")
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleBars runs the GetBars query for the {symbol} path value over the
// ?range= preset (defaults to 1M when omitted).
func (s *Server) handleBars(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	rng := r.URL.Query().Get("range")
	if rng == "" {
		rng = "1M"
	}

	result, err := s.d.GetBars.Handle(r.Context(), queries.GetBars{Symbol: symbol, Range: rng})
	if err != nil {
		switch {
		case errors.Is(err, marketdata.ErrSymbolNotFound):
			writeError(w, http.StatusNotFound, "symbol not found")
		case errors.Is(err, marketdata.ErrInvalidTicker), errors.Is(err, marketdata.ErrEmptyTicker):
			writeError(w, http.StatusBadRequest, "invalid symbol")
		case errors.Is(err, queries.ErrInvalidRange):
			writeError(w, http.StatusBadRequest, "invalid range")
		case errors.Is(err, marketdata.ErrRateLimited):
			writeError(w, http.StatusTooManyRequests, "rate limited, slow down")
		default:
			s.d.Log.WarnContext(r.Context(), "get bars failed", "symbol", symbol, "range", rng, "error", err)
			writeError(w, http.StatusBadGateway, "upstream provider error")
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleFairValue runs the GetFairValue query for the {symbol} path value.
func (s *Server) handleFairValue(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")

	result, err := s.d.GetFairValue.Handle(r.Context(), queries.GetFairValue{Symbol: symbol})
	if err != nil {
		switch {
		case errors.Is(err, marketdata.ErrSymbolNotFound):
			writeError(w, http.StatusNotFound, "symbol not found")
		case errors.Is(err, marketdata.ErrInvalidTicker), errors.Is(err, marketdata.ErrEmptyTicker):
			writeError(w, http.StatusBadRequest, "invalid symbol")
		case errors.Is(err, valuation.ErrInsufficientData):
			writeError(w, http.StatusUnprocessableEntity, "insufficient fundamentals to estimate fair value")
		case errors.Is(err, marketdata.ErrRateLimited):
			writeError(w, http.StatusTooManyRequests, "rate limited, slow down")
		default:
			s.d.Log.WarnContext(r.Context(), "get fair value failed", "symbol", symbol, "error", err)
			writeError(w, http.StatusBadGateway, "upstream provider error")
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleSearch runs the SearchInstruments query for the ?q= term. An optional
// ?limit= caps the result count; a bad limit is treated as unset (handler
// clamps it). Always returns a JSON array (empty for a blank query).
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := queries.SearchInstruments{Query: r.URL.Query().Get("q")}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			q.Limit = n
		}
	}

	results, err := s.d.Search.Handle(r.Context(), q)
	if err != nil {
		if errors.Is(err, marketdata.ErrRateLimited) {
			writeError(w, http.StatusTooManyRequests, "rate limited, slow down")
			return
		}
		s.d.Log.WarnContext(r.Context(), "search failed", "query", q.Query, "error", err)
		writeError(w, http.StatusBadGateway, "upstream provider error")
		return
	}
	writeJSON(w, http.StatusOK, results)
}

// --- Watchlists -------------------------------------------------------------

// handleListWatchlists returns all watchlist summaries.
func (s *Server) handleListWatchlists(w http.ResponseWriter, r *http.Request) {
	result, err := s.d.ListWatchlists.Handle(r.Context(), queries.ListWatchlists{})
	if err != nil {
		s.d.Log.WarnContext(r.Context(), "list watchlists failed", "error", err)
		writeError(w, http.StatusInternalServerError, "could not list watchlists")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleGetWatchlist returns one watchlist with a live quote per symbol.
func (s *Server) handleGetWatchlist(w http.ResponseWriter, r *http.Request) {
	result, err := s.d.GetWatchlist.Handle(r.Context(), queries.GetWatchlist{ID: r.PathValue("id")})
	if err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleCreateWatchlist mints an ID, runs the create command, and echoes the ID.
func (s *Server) handleCreateWatchlist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	newID := id.New()
	if err := s.d.Watchlists.Create(r.Context(), commands.CreateWatchlist{ID: newID, Name: body.Name}); err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": newID})
}

// handleRenameWatchlist renames a watchlist.
func (s *Server) handleRenameWatchlist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.d.Watchlists.Rename(r.Context(), commands.RenameWatchlist{ID: r.PathValue("id"), Name: body.Name}); err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeleteWatchlist deletes a watchlist.
func (s *Server) handleDeleteWatchlist(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Watchlists.Delete(r.Context(), commands.DeleteWatchlist{ID: r.PathValue("id")}); err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAddInstrument adds a symbol to a watchlist.
func (s *Server) handleAddInstrument(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Symbol string `json:"symbol"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.d.Watchlists.AddInstrument(r.Context(), commands.AddInstrument{ID: r.PathValue("id"), Symbol: body.Symbol}); err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRemoveInstrument removes a symbol from a watchlist.
func (s *Server) handleRemoveInstrument(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Watchlists.RemoveInstrument(r.Context(), commands.RemoveInstrument{ID: r.PathValue("id"), Symbol: r.PathValue("symbol")}); err != nil {
		s.writeWatchlistError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeWatchlistError maps domain/command errors to HTTP status codes.
func (s *Server) writeWatchlistError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, watchlist.ErrNotFound):
		writeError(w, http.StatusNotFound, "watchlist not found")
	case errors.Is(err, watchlist.ErrEmptyID):
		writeError(w, http.StatusBadRequest, "invalid watchlist id")
	case errors.Is(err, watchlist.ErrNameEmpty), errors.Is(err, watchlist.ErrNameTooLong):
		writeError(w, http.StatusBadRequest, "invalid watchlist name")
	case errors.Is(err, marketdata.ErrInvalidTicker), errors.Is(err, marketdata.ErrEmptyTicker):
		writeError(w, http.StatusBadRequest, "invalid symbol")
	case errors.Is(err, watchlist.ErrDuplicateSymbol):
		writeError(w, http.StatusConflict, "symbol already in watchlist")
	case errors.Is(err, watchlist.ErrSymbolNotPresent):
		writeError(w, http.StatusNotFound, "symbol not in watchlist")
	default:
		s.d.Log.WarnContext(r.Context(), "watchlist request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "watchlist operation failed")
	}
}

// decodeJSON decodes a JSON request body, writing a 400 and returning false on
// malformed input.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
