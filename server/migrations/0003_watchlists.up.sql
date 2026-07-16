-- Watchlists and their ordered symbols. Single-user for now (no owner column);
-- a per-user scope can be added later without touching the domain. Items cascade
-- on watchlist delete; (watchlist_id, symbol) is unique so duplicates can't land
-- even if a caller bypasses the aggregate.
CREATE TABLE IF NOT EXISTS watchlists (
    id         TEXT        PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS watchlist_items (
    watchlist_id TEXT    NOT NULL REFERENCES watchlists (id) ON DELETE CASCADE,
    symbol       TEXT    NOT NULL,
    position     INTEGER NOT NULL,
    PRIMARY KEY (watchlist_id, symbol)
);

CREATE INDEX IF NOT EXISTS watchlist_items_order
    ON watchlist_items (watchlist_id, position);
