// Package http is the inbound HTTP interface: routing, middleware, handlers, and
// DTO serialization. It depends on the application layer (query/command handlers)
// and translates between HTTP and use cases. It contains no business logic.
package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"finance-terminal/server/internal/application/queries"
	"finance-terminal/server/internal/domain/marketdata"
)

// Server wires routes to application handlers and exposes an http.Handler.
type Server struct {
	mux           *http.ServeMux
	log           *slog.Logger
	allowedOrigin string
	ping          queries.PingHandler
	getQuote      queries.GetQuoteHandler
}

// NewServer builds the HTTP server with its dependencies injected from the
// composition root.
func NewServer(log *slog.Logger, allowedOrigin string, ping queries.PingHandler, getQuote queries.GetQuoteHandler) *Server {
	s := &Server{
		mux:           http.NewServeMux(),
		log:           log,
		allowedOrigin: allowedOrigin,
		ping:          ping,
		getQuote:      getQuote,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/ping", s.handlePing)
	s.mux.HandleFunc("GET /api/quote/{symbol}", s.handleQuote)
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
	result, err := s.ping.Handle(r.Context(), queries.Ping{})
	if err != nil {
		s.log.WarnContext(r.Context(), "ping degraded", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, result)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleQuote runs the GetQuote query for the {symbol} path value.
func (s *Server) handleQuote(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")

	result, err := s.getQuote.Handle(r.Context(), queries.GetQuote{Symbol: symbol})
	if err != nil {
		switch {
		case errors.Is(err, marketdata.ErrSymbolNotFound):
			writeError(w, http.StatusNotFound, "symbol not found")
		case errors.Is(err, marketdata.ErrInvalidTicker), errors.Is(err, marketdata.ErrEmptyTicker):
			writeError(w, http.StatusBadRequest, "invalid symbol")
		default:
			s.log.WarnContext(r.Context(), "get quote failed", "symbol", symbol, "error", err)
			writeError(w, http.StatusBadGateway, "upstream provider error")
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
