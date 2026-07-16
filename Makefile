# Finance Terminal — developer task runner.
# Run `make help` for the list of targets.

# Load .env (if present) and export its vars to recipe subprocesses (go run,
# migrate, etc.). Values here win over the defaults below.
-include .env
export

DATABASE_URL ?= postgres://terminal:terminal@localhost:55432/terminal?sslmode=disable
MIGRATIONS_DIR := server/migrations
HOST_ALIAS := finance-terminal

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

## test-integration: run DB-backed integration tests (needs Postgres; see db-up + migrate-up)
.PHONY: test-integration
test-integration:
	cd server && TEST_DATABASE_URL="$(DATABASE_URL)" go test -tags=integration ./...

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

# --- Docker stack -----------------------------------------------------------

## up: build & start the full stack (web + server + db + migrations) in background
.PHONY: up
up:
	docker compose up -d --build

## up-fg: start the full stack in the foreground (Ctrl-C to stop)
.PHONY: up-fg
up-fg:
	docker compose up --build

## down: stop the full stack
.PHONY: down
down:
	docker compose down

## docker-build: build the server and web images
.PHONY: docker-build
docker-build:
	docker compose build

## logs: follow logs from all stack services
.PHONY: logs
logs:
	docker compose logs -f

## ps: show stack container status
.PHONY: ps
ps:
	docker compose ps

## hosts-add: map finance-terminal -> 127.0.0.1 in /etc/hosts (needs sudo; one-time)
.PHONY: hosts-add
hosts-add:
	@grep -q '[[:space:]]$(HOST_ALIAS)$$' /etc/hosts && echo "$(HOST_ALIAS) already in /etc/hosts" || \
		(echo "127.0.0.1 $(HOST_ALIAS)" | sudo tee -a /etc/hosts >/dev/null && echo "added: 127.0.0.1 $(HOST_ALIAS)")

# --- Aggregate --------------------------------------------------------------

## test: run all tests (backend + frontend)
.PHONY: test
test: test-server test-web

## check: vet + all tests + frontend build
.PHONY: check
check: vet test build-web
