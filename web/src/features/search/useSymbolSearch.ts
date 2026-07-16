import { useEffect, useState } from "react";
import { api, type InstrumentResult } from "../../lib/api";

export type SearchState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; results: InstrumentResult[] }
  | { status: "error" };

/**
 * useSymbolSearch debounces `query`, searches instruments, and tracks the
 * request state. A blank query resets to idle without hitting the network.
 * In-flight requests are aborted when the query changes or on unmount, so only
 * the latest keystroke's results ever land in state.
 */
export function useSymbolSearch(query: string, debounceMs = 150): SearchState {
  const [state, setState] = useState<SearchState>({ status: "idle" });

  useEffect(() => {
    const trimmed = query.trim();
    if (!trimmed) {
      setState({ status: "idle" });
      return;
    }

    const ctrl = new AbortController();
    const timer = setTimeout(() => {
      setState({ status: "loading" });
      api
        .search(trimmed, ctrl.signal)
        .then((results) => setState({ status: "success", results }))
        .catch((err: unknown) => {
          if (err instanceof DOMException && err.name === "AbortError") return;
          setState({ status: "error" });
        });
    }, debounceMs);

    return () => {
      clearTimeout(timer);
      ctrl.abort();
    };
  }, [query, debounceMs]);

  return state;
}
