# Finance Terminal

A Bloomberg-terminal-style finance application. Real-time and historical market data,
watchlists, charts, and analytics presented in a dense, keyboard-driven, minimalist UI.

> **Status:** greenfield. The structure below is the agreed target. When something here
> conflicts with the code, fix the code or update this file — don't let them drift.

## Stack

- **Frontend:** React + TypeScript (strict mode). Vite. No CSS frameworks — hand-rolled
  minimalist styling.
- **Backend:** Go. Standard library HTTP where practical; introduce dependencies only when
  they earn their place.
- **Persistence:** PostgreSQL.
- **Market data:** **Alpaca** is the first provider (free tier: real-time IEX WebSocket,
  full historical bars, news; commercial-friendly, API-key only). All providers sit behind a
  port (adapter pattern) so we can add or swap vendors without touching domain/application
  code. Planned upgrade path for consolidated/production data: **IBKR** or **Polygon (paid)**.
  Optional **Finnhub** adapter for fundamentals. See [docs/ROADMAP.md](docs/ROADMAP.md).
- **Instrument scope:** **equities only** at launch.
- **Real-time transport:** **WebSockets** (backend → client).
- **Testing:** non-negotiable. See [Testing](#testing).

## Repository layout

```
/web        React + TypeScript client
/server     Go backend
/docs       Architecture decisions, domain notes
              ROADMAP.md — phased feature plan & source of truth for what we build
```

## Architecture: CQRS + DDD (backend)

The Go backend is organized around Domain-Driven Design with a strict Command/Query split.
Dependencies point **inward**: `interfaces → application → domain`, and
`infrastructure → (implements ports defined in) domain/application`. The domain layer
imports nothing from the outer layers.

```
/server
  /cmd/terminal           main entrypoint, wiring/composition root
  /internal
    /domain               entities, value objects, aggregates, domain events, repository
                          interfaces (ports). Pure Go, no I/O, no framework imports.
    /application
      /commands           write side: command structs + handlers (mutate state)
      /queries            read side: query structs + handlers (read models, never mutate)
    /infrastructure
      /marketdata         provider adapters (one package per vendor) behind a domain port;
                          start with free providers, swappable without touching domain/app
      /postgres           persistence adapters implementing domain repository ports
      /cache              caching adapters
    /interfaces
      /http               handlers, routing, DTOs, serialization
```

**CQRS rules**
- Commands change state and return only an ack/error (or an identifier) — never a read model.
- Queries are read-only, may bypass aggregates, and return DTOs shaped for the UI.
- Never call a command handler from a query handler, or vice versa.
- Keep command/query handlers thin: validate input, load/save via ports, invoke domain logic.

**DDD rules**
- Business logic lives in the domain layer, not in handlers or infrastructure.
- Outer layers depend on domain interfaces (ports), not concrete adapters.
- Use value objects for domain concepts (e.g. `Ticker`, `Money`, `Price`) — avoid passing
  raw `string`/`float64` around.

## Frontend conventions

```
/web/src
  /features/<feature>     feature-scoped components, hooks, api calls, types, tests
  /components             shared, presentation-only components
  /lib                    api client, formatting, utilities
  /styles                 global tokens (colors, spacing, type scale)
```

- Feature-first organization; colocate tests with the code they cover.
- API calls go through a single typed client in `/web/src/lib`; components don't `fetch`
  directly.
- Types mirror backend query DTOs — keep them in sync.

## Design principles

- **Minimalist & dense.** Information density over decoration. Monospace-leaning, dark by
  default, keyboard-first. No gratuitous animation, gradients, or chrome.
- Every pixel earns its place. When in doubt, remove.

## Testing

Rigorous testing is a hard requirement — treat untested code as incomplete.

- **Go:** table-driven tests with the standard `testing` package. Domain logic must have
  unit tests with no I/O. Command/query handlers tested with fake adapters implementing the
  ports. HTTP layer tested with `httptest`. Run with `go test ./...`.
- **React:** Vitest + React Testing Library. Test behavior, not implementation. Cover
  hooks, the api client, and feature components.
- Write tests alongside the code in the same change, not after.
- A change is not done until its tests pass.

## Commands

> Fill in as the project takes shape.

```
# Backend
cd server && go test ./...
cd server && go run ./cmd/terminal

# Frontend
cd web && npm test
cd web && npm run dev
```

## Conventions

- Match the style of surrounding code. Keep diffs minimal and focused.
- Errors: wrap with context in Go (`fmt.Errorf("...: %w", err)`); never swallow.
- Keep the domain layer free of framework and I/O imports — this is the load-bearing rule.
