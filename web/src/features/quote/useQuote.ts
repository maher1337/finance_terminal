import { useEffect, useState } from "react";
import { api, ApiError, type QuoteResult } from "../../lib/api";

export type QuoteState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; quote: QuoteResult; updatedAt: number }
  | { status: "error"; message: string };

/** Default poll interval. Kept modest to respect provider rate limits; the
 *  backend quote cache absorbs anything tighter across clients/panels. */
export const DEFAULT_POLL_MS = 10_000;

/**
 * useQuote fetches the quote for `symbol` and then re-fetches every `pollMs`
 * (set pollMs <= 0 to disable polling). `updatedAt` records when the currently
 * displayed quote was received, so the UI can show its age/staleness.
 *
 * Background polls never flash the loading state, and a failed poll keeps the
 * last good quote on screen (it simply ages) — only the initial load surfaces
 * an error. In-flight requests are aborted on symbol change/unmount.
 */
export function useQuote(
  symbol: string | null,
  pollMs: number = DEFAULT_POLL_MS,
): QuoteState {
  const [state, setState] = useState<QuoteState>({ status: "idle" });

  useEffect(() => {
    if (!symbol) {
      setState({ status: "idle" });
      return;
    }

    let cancelled = false;
    let haveQuote = false;
    const inFlight = new Set<AbortController>();

    async function load(initial: boolean) {
      const ctrl = new AbortController();
      inFlight.add(ctrl);
      if (initial) setState({ status: "loading" });
      try {
        const quote = await api.quote(symbol!, ctrl.signal);
        if (cancelled) return;
        haveQuote = true;
        setState({ status: "success", quote, updatedAt: Date.now() });
      } catch (err: unknown) {
        if (cancelled) return;
        if (err instanceof DOMException && err.name === "AbortError") return;
        // Keep the last good quote on a background-poll failure — it just goes
        // stale. Only surface an error when we have nothing to show.
        if (!haveQuote) {
          setState({ status: "error", message: messageFor(err, symbol!) });
        }
      } finally {
        inFlight.delete(ctrl);
      }
    }

    void load(true);
    const timer =
      pollMs > 0 ? setInterval(() => void load(false), pollMs) : undefined;

    return () => {
      cancelled = true;
      if (timer) clearInterval(timer);
      inFlight.forEach((c) => c.abort());
    };
  }, [symbol, pollMs]);

  return state;
}

function messageFor(err: unknown, symbol: string): string {
  if (err instanceof ApiError) {
    if (err.status === 404) return `No data for ${symbol}`;
    if (err.status === 400) return `Invalid symbol: ${symbol}`;
    if (err.status === 429) return "Rate limited — slow down";
    return `Provider error (${err.status})`;
  }
  return "Network error";
}
