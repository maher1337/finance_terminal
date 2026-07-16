import { useCallback, useEffect, useState } from "react";
import { api, type WatchlistView } from "../../lib/api";

export type WatchlistState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; view: WatchlistView }
  | { status: "error" };

/** Poll interval for a watchlist's live quotes. */
export const WATCHLIST_POLL_MS = 10_000;

/**
 * useWatchlist loads a single watchlist (with live quotes) for `id`, re-fetching
 * on `id` change, on the poll interval, and on demand via `reload` (used after
 * add/remove). Background refreshes keep the last view on screen rather than
 * flashing loading; a failed poll retains the current data.
 */
export function useWatchlist(
  id: string | null,
  pollMs: number = WATCHLIST_POLL_MS,
): { state: WatchlistState; reload: () => void } {
  const [state, setState] = useState<WatchlistState>({ status: "idle" });
  const [nonce, setNonce] = useState(0);

  const reload = useCallback(() => setNonce((n) => n + 1), []);

  useEffect(() => {
    if (!id) {
      setState({ status: "idle" });
      return;
    }

    let cancelled = false;
    let loaded = false;
    const inFlight = new Set<AbortController>();

    async function load(initial: boolean) {
      const ctrl = new AbortController();
      inFlight.add(ctrl);
      if (initial) setState({ status: "loading" });
      try {
        const view = await api.watchlists.get(id!, ctrl.signal);
        if (cancelled) return;
        loaded = true;
        setState({ status: "success", view });
      } catch (err: unknown) {
        if (cancelled) return;
        if (err instanceof DOMException && err.name === "AbortError") return;
        if (!loaded) setState({ status: "error" });
      } finally {
        inFlight.delete(ctrl);
      }
    }

    void load(true);
    const timer = pollMs > 0 ? setInterval(() => void load(false), pollMs) : undefined;

    return () => {
      cancelled = true;
      if (timer) clearInterval(timer);
      inFlight.forEach((c) => c.abort());
    };
  }, [id, pollMs, nonce]);

  return { state, reload };
}
