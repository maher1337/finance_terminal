// Package application holds the CQRS use-case layer: command handlers (writes)
// and query handlers (reads). It depends on the domain (and its ports) but never
// on infrastructure or interfaces.
package application

import "context"

// CommandHandler handles a write. Per our CQRS rules, a command mutates state and
// returns only an error — never a read model. Where a command must surface a
// generated identifier, carry it on the command struct rather than returning it.
type CommandHandler[C any] interface {
	Handle(ctx context.Context, cmd C) error
}

// QueryHandler handles a read. Queries are side-effect free and return a read
// model (DTO) shaped for the caller. A query handler must never mutate state.
//
// Splitting the two interfaces by signature makes the CQRS rule compile-time
// enforceable: a command cannot accidentally return a read model, and a query
// cannot be written as a no-result mutation.
type QueryHandler[Q any, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}
