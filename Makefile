# Finance Terminal — developer task runner.
# Run `make help` for the list of targets.

# Load .env (if present) and export its vars to recipe subprocesses (go run,
# migrate, etc.). Values here win over the defaults below.
-include .env
export

DATABASE_URL ?= postgres://terminal:terminal@localhost:55432/terminal?sslmode=disable
MIGRATIONS_DIR := server/migrations

.DEFAULT_GOAL := help

## help: list available targets
.PHONY: help
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'

# --- Infrastructure ---------------------------------------------------------

## db-up: start PostgreSQL (docker compose)
.PHONY: db-up
db-up:
	docker compose up -d postgres

## db-down: stop PostgreSQL
.PHONY: db-down
db-down:
	docker compose down

## db-reset: destroy and recreate the database volume
.PHONY: db-reset
db-reset:
	docker compose down -v
	docker compose up -d postgres

# --- Migrations (golang-migrate) -------------------------------------------

## migrate-up: apply all pending migrations
.PHONY: migrate-up
migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

## migrate-down: roll back the most recent migration
.PHONY: migrate-down
migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down 1

## migrate-create name=<name>: scaffold a new migration pair
.PHONY: migrate-create
migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# --- Backend ----------------------------------------------------------------

## server: run the backend API
.PHONY: server
server:
	cd server && go run ./cmd/terminal

## test-server: run Go tests
.PHONY: test-server
test-server:
	cd server && go test ./...

## vet: run go vet
.PHONY: vet
vet:
	cd server && go vet ./...

# --- Frontend ---------------------------------------------------------------

## web: run the Vite dev server
.PHONY: web
web:
	cd web && npm run dev

## test-web: run frontend tests
.PHONY: test-web
test-web:
	cd web && npm test

## build-web: type-check and build the frontend
.PHONY: build-web
build-web:
	cd web && npm run build

# --- Aggregate --------------------------------------------------------------

## test: run all tests (backend + frontend)
.PHONY: test
test: test-server test-web

## check: vet + all tests + frontend build
.PHONY: check
check: vet test build-web
