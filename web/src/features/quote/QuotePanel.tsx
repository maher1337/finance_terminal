import { useEffect, useState } from "react";
import { DEFAULT_POLL_MS, useQuote } from "./useQuote";
import {
  direction,
  formatAge,
  formatChange,
  formatPercent,
  formatPrice,
  formatVolume,
} from "./format";
import type { QuoteResult } from "../../lib/api";
import "./QuotePanel.css";

/**
 * QuotePanel renders the auto-refreshing quote for a symbol, or its
 * loading/error state. `pollMs` controls the refresh cadence (see useQuote).
 */
export function QuotePanel({
  symbol,
  pollMs = DEFAULT_POLL_MS,
}: {
  symbol: string;
  pollMs?: number;
}) {
  const state = useQuote(symbol, pollMs);

  switch (state.status) {
    case "idle":
      return null;
    case "loading":
      return <div className="quote quote--msg">loading {symbol}…</div>;
    case "error":
      return <div className="quote quote--err">{state.message}</div>;
    case "success":
      // Consider the quote stale once it's older than two poll intervals — a
      // poll (or several) has been missed. Falls back to 20s if polling is off.
      return (
        <QuoteBody
          quote={state.quote}
          updatedAt={state.updatedAt}
          staleAfterMs={pollMs > 0 ? pollMs * 2 : 20_000}
        />
      );
  }
}

function QuoteBody({
  quote,
  updatedAt,
  staleAfterMs,
}: {
  quote: QuoteResult;
  updatedAt: number;
  staleAfterMs: number;
}) {
  const dir = direction(quote.change);
  return (
    <div className="quote" data-testid="quote-body">
      <div className="quote__head">
        <span className="quote__symbol">{quote.symbol}</span>
        <span className={`quote__last quote__last--${dir}`}>
          {formatPrice(quote.last)}
        </span>
        <span className={`quote__change quote__change--${dir}`}>
          {formatChange(quote.change)} ({formatPercent(quote.changePercent)})
        </span>
        <Freshness updatedAt={updatedAt} staleAfterMs={staleAfterMs} />
      </div>
      <dl className="quote__stats">
        <Stat label="PREV CLOSE" value={formatPrice(quote.prevClose)} />
        <Stat label="VOLUME" value={formatVolume(quote.volume)} />
      </dl>
    </div>
  );
}

/** Freshness shows the live age of the displayed quote, dimming/warning as it
 *  goes stale. Ticks every second so the age stays current between polls. */
function Freshness({
  updatedAt,
  staleAfterMs,
}: {
  updatedAt: number;
  staleAfterMs: number;
}) {
  const now = useNow(1000);
  const age = now - updatedAt;
  const stale = age >= staleAfterMs;
  return (
    <span
      className={`quote__age${stale ? " quote__age--stale" : ""}`}
      data-testid="quote-age"
      title={new Date(updatedAt).toLocaleTimeString()}
    >
      {stale ? "⚠ " : ""}
      {formatAge(age)}
    </span>
  );
}

/** useNow returns a wall-clock timestamp that refreshes every `intervalMs`. */
function useNow(intervalMs: number): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), intervalMs);
    return () => clearInterval(id);
  }, [intervalMs]);
  return now;
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="stat">
      <dt className="stat__label">{label}</dt>
      <dd className="stat__value">{value}</dd>
    </div>
  );
}
