# Product Roadmap — Finance Terminal

A Bloomberg-style finance terminal: dense, keyboard-driven, real-time. This document is the
single source of truth for **what** we're building and **in what order**. It is intentionally
sequenced so each phase is shippable and builds on the last.

**Legend:** `[ ]` not started · `[~]` in progress · `[x]` done
**Priority:** P0 = must-have for that phase · P1 = should-have · P2 = nice-to-have

---

## Phase 0 — Foundations

Goal: a running skeleton, end-to-end, with CI and the architecture in place. No real features yet.

- [x] **P0** Monorepo scaffold (`/web`, `/server`, `/docs`)
- [x] **P0** Go backend skeleton: DDD layering, composition root, health endpoint
- [x] **P0** React + TS + Vite skeleton (strict mode), base layout shell
- [x] **P0** PostgreSQL setup + migrations tooling (docker-compose + golang-migrate)
- [x] **P0** CQRS command/query handler split + trivial end-to-end slice (ping query)
- [x] **P0** Market-data **provider port** + a fake/stub adapter (no real vendor yet)
- [x] **P0** Test harness both sides (`go test ./...`, Vitest)
- [ ] **P0** Wire the test harness into CI (no git/CI yet — set up on first push)
- [x] **P1** Dev environment: docker-compose (Postgres), Makefile task runner
- [x] **P1** Structured logging (slog + request logging middleware)
- [ ] **P1** Request tracing (correlation IDs) — deferred
- [x] **P1** Config/secrets loading (env-based), provider API-key plumbing

---

## Phase 1 — Core market data (read path)

Goal: look up an instrument and see a live-ish quote. First real vendor integration.

- [x] **P0** Integrate **Alpaca** market-data adapter behind the port (REST snapshot→quote,
      httptest-mocked; falls back to stub when no keys). Historical bars: Phase 2.
- [x] **P0** Domain: `Ticker`, `Quote`, `Money` value objects (change/% computed in domain)
- [x] **P0** Domain `Instrument` + Query: instrument lookup / symbol search (Alpaca assets
      catalog, cached + filtered locally behind the `InstrumentSearcher` port; stub for dev)
- [x] **P0** Query: current quote (last, prevClose, change, % change, volume)
- [x] **P0** Frontend: command bar (type a ticker → load it) — the terminal's primary nav
- [x] **P0** Frontend: quote view (single instrument summary, color-coded)
- [x] **P1** Provider rate-limit handling (429 → `ErrRateLimited` → HTTP 429) + caching layer
      (`QuoteCache` decorator in `/infrastructure/cache`, TTL via `QUOTE_CACHE_TTL`, default 2s)
- [x] **P1** Quote auto-refresh (polling every `pollMs`) with clear staleness indicator
      (live "as of Xs ago" age, warns/dims past 2× the poll interval)
- [ ] **P2** Second provider adapter to prove swap/fallback works

> **To go live:** add free Alpaca keys to `.env` (`ALPACA_KEY_ID`, `ALPACA_SECRET`); the
> composition root then selects the Alpaca adapter automatically instead of the stub.
> Free signup issues **paper** keys, so the trading host (used for symbol search) defaults
> to `paper-api.alpaca.markets`; set `ALPACA_TRADING_BASE_URL=https://api.alpaca.markets`
> only if you have live keys. (Quotes use `data.alpaca.markets`, which accepts either.)

---

## Phase 2 — Historical data & charting

Goal: price history and a clean, dense chart.

- [x] **P0** Query: historical OHLCV (intraday + daily) over selectable ranges (`GetBars`
      query + `BarProvider` port; Alpaca bars adapter (IEX feed) + stub synthetic series;
      range presets 1D/5D/1M/6M/1Y/5Y → interval+lookback resolved in the query)
- [x] **P0** Persist/cache historical series in Postgres (`BarStore` (pgx) + `BarCache`
      decorator: serves settled/closed bars from the DB and always re-fetches the forming
      tail so recent prices are never stale; intraday bypasses the cache; degrades gracefully
      when the DB is down. Migration `0002_bars`; prices stored as exact scaled ints)
- [x] **P0** Frontend: price chart (line + candlestick), range selector (1D/5D/1M/6M/1Y/5Y)
      (lightweight-charts; `/api/bars/{symbol}`; candles/line toggle)
- [ ] **P1** Volume sub-panel
- [x] **P1** Chart crosshair with precise value/date readout (via lightweight-charts crosshair)
- [ ] **P2** Comparison overlay (multiple instruments, normalized)
- [ ] **P2** Basic technical indicators (SMA, EMA, RSI, MACD, Bollinger)

---

## Phase 3 — Watchlists & persistent state (write path)

Goal: first real **commands**. Single-user, **no auth** — state is global/local to this
instance and persisted in Postgres.

- [x] **P0** Domain aggregate: `Watchlist` (`domain/watchlist`: ID value object, name +
      duplicate-symbol invariants, repository port)
- [x] **P0** Commands: create/rename/delete watchlist, add/remove instrument (first CQRS
      write side — `application/commands`; ids minted in the interface layer via `platform/id`)
- [x] **P0** Query: watchlist with live quotes (read model) — joins the repo with the quote
      provider, bounded-concurrent per-symbol fetch, degrades per-item on quote failure
- [x] **P0** Frontend: watchlist grid (dense, color-coded up/down; click-to-load; add/remove;
      polled live quotes). _Column sorting not yet implemented — follow-up._
- [x] **P1** Multiple watchlists + quick switching (sidebar list + select; create/delete)
- [ ] **P1** Persist layout/preferences
- [ ] **P2** Import/export watchlist

> Persistence: Postgres `WatchlistStore` (migration `0003_watchlists`, cascade delete) with an
> in-memory fallback when no DB is configured (ephemeral). REST: `GET/POST /api/watchlists`,
> `GET/PATCH/DELETE /api/watchlists/{id}`, `POST/DELETE /api/watchlists/{id}/items[/{symbol}]`.

---

## Phase 4 — Multi-panel terminal workspace

Goal: the "terminal" experience — multiple linked panels, keyboard-driven.

- [ ] **P0** Tiling/panel layout system (split panes, resizable)
- [ ] **P0** Keyboard command palette (Bloomberg-style function commands, e.g. `<ticker> GP`)
- [ ] **P0** Panel linking (select an instrument → linked panels update)
- [ ] **P1** Saveable workspace layouts
- [ ] **P1** Per-panel instrument context
- [ ] **P2** Tabbed workspaces

---

## Phase 5 — News & fundamentals

Goal: context around the numbers.

- [ ] **P0** News provider adapter (free source) behind a port
- [ ] **P0** Query: headlines per instrument + global feed
- [ ] **P0** Frontend: news panel with filtering
- [x] **P1** Fundamentals provider adapter: **Finnhub** (basic financials) behind the
      `FundamentalsProvider` port, long-TTL cache in front, stub fallback without a key
- [x] **P1** Fair value: domain valuation models (Graham number, P/E multiple via Graham's
      growth formula, 5y FCF DCF) + blended range & verdict; `GET /api/fairvalue/{symbol}`;
      frontend fair-value panel showing every model's estimate, upside, and inputs
- [ ] **P1** Company fundamentals: profile, key stats, financial statements
- [ ] **P1** Frontend: fundamentals/overview panel
- [ ] **P2** Earnings calendar
- [ ] **P2** Economic calendar / macro indicators

---

## Phase 6 — Real-time streaming

Goal: replace polling with push where the provider allows.

- [ ] **P0** WebSocket/SSE channel from backend to client
- [ ] **P0** Alpaca streaming adapter (IEX WebSocket feed) behind the port
- [ ] **P0** Frontend: live-updating quotes/watchlist/chart with flash-on-change
- [ ] **P1** Subscription management (subscribe/unsubscribe per visible panel)
- [ ] **P1** Backpressure / reconnection handling
- [ ] **P2** Time & sales (tick-by-tick) panel

---

## Phase 7 — Alerts & analytics

Goal: proactive, derived insight.

- [ ] **P0** Domain aggregate: `Alert` (price thresholds, % moves)
- [ ] **P0** Commands: create/update/delete alert; alert-evaluation worker
- [ ] **P0** Query + frontend: alert list and triggered-alert notifications
- [ ] **P1** Portfolio tracking: positions, cost basis, P&L
- [ ] **P1** Portfolio analytics: allocation, performance vs benchmark
- [ ] **P2** Screener (filter the universe by criteria)
- [ ] **P2** Options chain (if a free provider exists)

---

## Phase 8 — Hardening & polish

Goal: production-readiness.

- [ ] **P0** End-to-end / integration test suite across the stack
- [ ] **P0** Performance budget: panel render latency, data-fetch latency
- [ ] **P0** Provider failover + graceful degradation when a feed is down
- [ ] **P1** Accessibility pass (keyboard nav, contrast)
- [ ] **P1** Observability: metrics, dashboards, alerting on the backend
- [ ] **P1** Rate-limit / cost guardrails per provider
- [ ] **P2** Theming (beyond default dark)

---

## Cross-cutting (applies to every phase)

- **Testing first** — no feature ships without tests (unit + integration as appropriate).
- **Adapter discipline** — every external dependency (data, news, auth) sits behind a port.
- **CQRS discipline** — writes are commands, reads are queries; never mix.
- **Minimalist UI** — density over decoration; keyboard-first.

---

## Decisions made

- [x] **No auth / no users** for now — single-user local terminal. State is global and
      persisted in Postgres. Revisit if/when multi-user is needed (would add an auth phase
      and scope aggregates per user).
- [x] **Market-data provider:** **Alpaca** first (free real-time IEX WebSocket, full
      historical bars, free news, commercial-friendly, API-key only). Adapter port keeps
      this swappable; upgrade path is **IBKR** or **Polygon (paid)** for consolidated SIP
      data, and optionally **Finnhub** for fundamentals.
      _Caveat:_ Alpaca free real-time reflects the **IEX feed only** (partial volume), not
      the consolidated last price — acceptable for MVP, upgrade via adapter later.
- [x] **Instrument scope:** equities only at launch.
- [x] **Real-time transport:** WebSockets.
- [x] **Fundamentals source: Finnhub** (free key, simple REST, basic financials cover the
      fair-value models; commercial-friendly). Pulled forward from Phase 5 for the fair-value
      feature. Sits behind the `FundamentalsProvider` port with a stub fallback, so SEC EDGAR
      or FMP can be added later without touching domain/application code.
- [x] **Fair value = multi-model, transparent.** Classic models computed in the domain
      (Graham number, Graham growth-formula P/E multiple, 5y FCF DCF with fixed 9% discount /
      2.5% terminal growth), blended into a range with an under/fair/over verdict (±15% band).
      Inputs and assumptions are always surfaced in the UI — no black-box number.

## Open questions / decisions to make

- [ ] (none right now)
