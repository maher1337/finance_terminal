# Finance Terminal

A Bloomberg-style finance terminal: dense, keyboard-driven, real-time market data for
equities. React + TypeScript client, Go backend (CQRS + DDD), PostgreSQL.

See [CLAUDE.md](CLAUDE.md) for architecture and conventions, and
[docs/ROADMAP.md](docs/ROADMAP.md) for the feature plan.

## Prerequisites

- Go 1.26+
- Node 20+ / npm
- Docker (for PostgreSQL)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (`brew install golang-migrate`)

## Quick start

```bash
# 1. Start PostgreSQL and apply migrations
make db-up
make migrate-up

# 2. Backend (http://localhost:8080)
make server

# 3. Frontend (http://localhost:5173) — in another terminal
cd web && npm install   # first run only
make web
```

The client proxies `/api` to the backend, so opening the web app shows the connection
status badge driven by the backend `Ping` query.

## Common tasks

```bash
make help        # list all targets
make check       # vet + all tests + frontend build
make test        # backend + frontend tests
```

## Layout

```
server/   Go backend — DDD layering (domain / application / infrastructure / interfaces)
web/      React + TypeScript client (Vite)
docs/     Roadmap and architecture notes
```
