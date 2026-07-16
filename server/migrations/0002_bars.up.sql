-- Historical OHLCV bars, cached from the market-data provider. Prices are stored
-- as scaled integers (amount * 10000, matching the domain Money value object) so
-- they round-trip exactly with no floating-point drift. One row per
-- (symbol, interval, bar timestamp); re-fetches upsert by that key.
CREATE TABLE IF NOT EXISTS bars (
    symbol    TEXT        NOT NULL,
    interval  TEXT        NOT NULL,
    ts        TIMESTAMPTZ NOT NULL,
    open_e4   BIGINT      NOT NULL,
    high_e4   BIGINT      NOT NULL,
    low_e4    BIGINT      NOT NULL,
    close_e4  BIGINT      NOT NULL,
    volume    BIGINT      NOT NULL,
    PRIMARY KEY (symbol, interval, ts)
);
