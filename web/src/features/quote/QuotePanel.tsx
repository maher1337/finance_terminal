import { useQuote } from "./useQuote";
import {
  direction,
  formatChange,
  formatPercent,
  formatPrice,
  formatVolume,
} from "./format";
import type { QuoteResult } from "../../lib/api";
import "./QuotePanel.css";

/** QuotePanel renders the current quote for a symbol, or its loading/error state. */
export function QuotePanel({ symbol }: { symbol: string }) {
  const state = useQuote(symbol);

  switch (state.status) {
    case "idle":
      return null;
    case "loading":
      return <div className="quote quote--msg">loading {symbol}…</div>;
    case "error":
      return <div className="quote quote--err">{state.message}</div>;
    case "success":
      return <QuoteBody quote={state.quote} />;
  }
}

function QuoteBody({ quote }: { quote: QuoteResult }) {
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
      </div>
      <dl className="quote__stats">
        <Stat label="PREV CLOSE" value={formatPrice(quote.prevClose)} />
        <Stat label="VOLUME" value={formatVolume(quote.volume)} />
      </dl>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="stat">
      <dt className="stat__label">{label}</dt>
      <dd className="stat__value">{value}</dd>
    </div>
  );
}
