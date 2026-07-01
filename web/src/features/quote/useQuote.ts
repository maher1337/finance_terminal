import { useEffect, useState } from "react";
import { api, ApiError, type QuoteResult } from "../../lib/api";

export type QuoteState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; quote: QuoteResult }
  | { status: "error"; message: string };

/**
 * useQuote fetches the quote for `symbol` and tracks loading/error state.
 * Passing null/empty leaves it idle. Re-fetches when the symbol changes and
 * aborts in-flight requests on change/unmount.
 */
export function useQuote(symbol: string | null): QuoteState {
  const [state, setState] = useState<QuoteState>({ status: "idle" });

  useEffect(() => {
    if (!symbol) {
      setState({ status: "idle" });
      return;
    }

    const ctrl = new AbortController();
    setState({ status: "loading" });

    api
      .quote(symbol, ctrl.signal)
      .then((quote) => setState({ status: "success", quote }))
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === "AbortError") return;
        setState({ status: "error", message: messageFor(err, symbol) });
      });

    return () => ctrl.abort();
  }, [symbol]);

  return state;
}

function messageFor(err: unknown, symbol: string): string {
  if (err instanceof ApiError) {
    if (err.status === 404) return `No data for ${symbol}`;
    if (err.status === 400) return `Invalid symbol: ${symbol}`;
    return `Provider error (${err.status})`;
  }
  return "Network error";
}
