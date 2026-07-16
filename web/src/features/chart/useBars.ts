import { useEffect, useState } from "react";
import { api, ApiError, type BarsResult, type Range } from "../../lib/api";

export type BarsState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; data: BarsResult }
  | { status: "error"; message: string };

/**
 * useBars fetches the historical series for `symbol` at `range`, refetching
 * whenever either changes and aborting the in-flight request on change/unmount.
 * Unlike quotes, history isn't polled — it's re-fetched only on user action.
 */
export function useBars(symbol: string | null, range: Range): BarsState {
  const [state, setState] = useState<BarsState>({ status: "idle" });

  useEffect(() => {
    if (!symbol) {
      setState({ status: "idle" });
      return;
    }

    const ctrl = new AbortController();
    setState({ status: "loading" });

    api
      .bars(symbol, range, ctrl.signal)
      .then((data) => setState({ status: "success", data }))
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === "AbortError") return;
        setState({ status: "error", message: messageFor(err, symbol) });
      });

    return () => ctrl.abort();
  }, [symbol, range]);

  return state;
}

function messageFor(err: unknown, symbol: string): string {
  if (err instanceof ApiError) {
    if (err.status === 404) return `No history for ${symbol}`;
    if (err.status === 400) return `Invalid request for ${symbol}`;
    if (err.status === 429) return "Rate limited — slow down";
    return `Provider error (${err.status})`;
  }
  return "Network error";
}
