// Package queries contains the read side of CQRS: query structs and their
// handlers. Handlers here are side-effect free and return read models.
package queries

import (
	"context"

	"finance-terminal/server/internal/domain/marketdata"
)

// Ping is a read that verifies the system and its market-data provider are
// healthy. It is the trivial end-to-end slice that exercises the full wiring:
// HTTP -> query handler -> domain port -> provider adapter.
type Ping struct{}

// PingResult is the read model returned to the caller.
type PingResult struct {
	Status   string `json:"status"`
	Provider string `json:"provider"`
}

// PingHandler implements application.QueryHandler[Ping, PingResult].
type PingHandler struct {
	provider marketdata.Provider
}

// NewPingHandler wires the handler with a market-data provider port. The concrete
// adapter is chosen in the composition root.
func NewPingHandler(p marketdata.Provider) PingHandler {
	return PingHandler{provider: p}
}

// Handle reports "ok" when the provider responds, or "degraded" with the error
// when it does not.
func (h PingHandler) Handle(ctx context.Context, _ Ping) (PingResult, error) {
	if err := h.provider.Ping(ctx); err != nil {
		return PingResult{Status: "degraded", Provider: h.provider.Name()}, err
	}
	return PingResult{Status: "ok", Provider: h.provider.Name()}, nil
}
