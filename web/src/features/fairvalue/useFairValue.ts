import { useEffect, useState } from "react";
import { api, ApiError, type FairValueResult } from "../../lib/api";

export type FairValueState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; assessment: FairValueResult }
  | { status: "error"; message: string };

/**
 * useFairValue fetches the fair-value assessment for `symbol` once per symbol.
 * Fundamentals move on a reporting cadence, not tick-by-tick, so there is no
 * polling — the backend caches them and a symbol change refetches. In-flight
 * requests are aborted on symbol change/unmount.
 */
export function useFairValue(symbol: string | null): FairValueState {
  const [state, setState] = useState<FairValueState>({ status: "idle" });

  useEffect(() => {
    if (!symbol) {
      setState({ status: "idle" });
      return;
    }

    const ctrl = new AbortController();
    setState({ status: "loading" });
    api
      .fairValue(symbol, ctrl.signal)
      .then((assessment) => setState({ status: "success", assessment }))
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
    if (err.status === 404) return `No fundamentals for ${symbol}`;
    if (err.status === 400) return `Invalid symbol: ${symbol}`;
    if (err.status === 422) return `Not enough fundamentals to value ${symbol}`;
    if (err.status === 429) return "Rate limited — slow down";
    return `Provider error (${err.status})`;
  }
  return "Network error";
}
