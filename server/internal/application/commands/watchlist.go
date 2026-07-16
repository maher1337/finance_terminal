// Package commands contains the write side of CQRS: command structs and their
// handlers. A handler validates input, loads/saves aggregates via repository
// ports, and invokes domain logic. Per our CQRS rules a command mutates state
// and returns only an error — generated identifiers are carried on the command
// struct by the caller, never returned from Handle.
package commands

import (
	"context"
	"fmt"

	"finance-terminal/server/internal/domain/marketdata"
	"finance-terminal/server/internal/domain/watchlist"
)

// CreateWatchlist creates a new, empty watchlist. The caller supplies the ID
// (generated in the interface layer) so the command need not return one.
type CreateWatchlist struct {
	ID   string
	Name string
}

// RenameWatchlist changes a watchlist's name.
type RenameWatchlist struct {
	ID   string
	Name string
}

// DeleteWatchlist removes a watchlist.
type DeleteWatchlist struct {
	ID string
}

// AddInstrument adds a symbol to a watchlist.
type AddInstrument struct {
	ID     string
	Symbol string
}

// RemoveInstrument removes a symbol from a watchlist.
type RemoveInstrument struct {
	ID     string
	Symbol string
}

// WatchlistHandler handles all watchlist write commands against the repository
// port. It is intentionally one type: the commands share the same dependency
// and aggregate, and keeping them together mirrors the aggregate boundary.
type WatchlistHandler struct {
	repo watchlist.Repository
}

// NewWatchlistHandler wires the handler with a watchlist repository port.
func NewWatchlistHandler(repo watchlist.Repository) WatchlistHandler {
	return WatchlistHandler{repo: repo}
}

// Create validates the id/name, builds the aggregate, and persists it.
func (h WatchlistHandler) Create(ctx context.Context, cmd CreateWatchlist) error {
	id, err := watchlist.NewID(cmd.ID)
	if err != nil {
		return fmt.Errorf("create watchlist: %w", err)
	}
	w, err := watchlist.New(id, cmd.Name)
	if err != nil {
		return fmt.Errorf("create watchlist: %w", err)
	}
	if err := h.repo.Save(ctx, w); err != nil {
		return fmt.Errorf("create watchlist: %w", err)
	}
	return nil
}

// Rename loads the watchlist, renames it, and saves.
func (h WatchlistHandler) Rename(ctx context.Context, cmd RenameWatchlist) error {
	w, err := h.load(ctx, cmd.ID)
	if err != nil {
		return fmt.Errorf("rename watchlist: %w", err)
	}
	if err := w.Rename(cmd.Name); err != nil {
		return fmt.Errorf("rename watchlist: %w", err)
	}
	if err := h.repo.Save(ctx, w); err != nil {
		return fmt.Errorf("rename watchlist: %w", err)
	}
	return nil
}

// Delete removes the watchlist by ID.
func (h WatchlistHandler) Delete(ctx context.Context, cmd DeleteWatchlist) error {
	id, err := watchlist.NewID(cmd.ID)
	if err != nil {
		return fmt.Errorf("delete watchlist: %w", err)
	}
	if err := h.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete watchlist: %w", err)
	}
	return nil
}

// AddInstrument validates the symbol, adds it to the watchlist, and saves.
func (h WatchlistHandler) AddInstrument(ctx context.Context, cmd AddInstrument) error {
	ticker, err := marketdata.NewTicker(cmd.Symbol)
	if err != nil {
		return fmt.Errorf("add instrument: %w", err)
	}
	w, err := h.load(ctx, cmd.ID)
	if err != nil {
		return fmt.Errorf("add instrument: %w", err)
	}
	if err := w.Add(ticker); err != nil {
		return fmt.Errorf("add instrument: %w", err)
	}
	if err := h.repo.Save(ctx, w); err != nil {
		return fmt.Errorf("add instrument: %w", err)
	}
	return nil
}

// RemoveInstrument validates the symbol, removes it, and saves.
func (h WatchlistHandler) RemoveInstrument(ctx context.Context, cmd RemoveInstrument) error {
	ticker, err := marketdata.NewTicker(cmd.Symbol)
	if err != nil {
		return fmt.Errorf("remove instrument: %w", err)
	}
	w, err := h.load(ctx, cmd.ID)
	if err != nil {
		return fmt.Errorf("remove instrument: %w", err)
	}
	if err := w.Remove(ticker); err != nil {
		return fmt.Errorf("remove instrument: %w", err)
	}
	if err := h.repo.Save(ctx, w); err != nil {
		return fmt.Errorf("remove instrument: %w", err)
	}
	return nil
}

func (h WatchlistHandler) load(ctx context.Context, rawID string) (*watchlist.Watchlist, error) {
	id, err := watchlist.NewID(rawID)
	if err != nil {
		return nil, err
	}
	return h.repo.FindByID(ctx, id)
}
