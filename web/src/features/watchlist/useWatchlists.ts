import { useCallback, useEffect, useState } from "react";
import { api, type WatchlistSummary } from "../../lib/api";

export type WatchlistsState =
  | { status: "loading" }
  | { status: "success"; items: WatchlistSummary[] }
  | { status: "error" };

/**
 * useWatchlists loads the list of watchlist summaries and exposes a `reload`
 * to refresh after a create/delete. Read-only; no polling (the list changes
 * only on user action).
 */
export function useWatchlists(): {
  state: WatchlistsState;
  reload: () => void;
} {
  const [state, setState] = useState<WatchlistsState>({ status: "loading" });
  const [nonce, setNonce] = useState(0);

  const reload = useCallback(() => setNonce((n) => n + 1), []);

  useEffect(() => {
    const ctrl = new AbortController();
    api.watchlists
      .list(ctrl.signal)
      .then((items) => setState({ status: "success", items }))
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === "AbortError") return;
        setState({ status: "error" });
      });
    return () => ctrl.abort();
  }, [nonce]);

  return { state, reload };
}
