import { afterEach, describe, expect, it, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { useQuote } from "./useQuote";

function quoteBody(last: number) {
  return {
    symbol: "AAPL",
    last,
    prevClose: 148,
    change: 1,
    changePercent: 1,
    volume: 1,
    time: "2026-06-30T18:00:00Z",
  };
}

function currentLast(state: ReturnType<typeof useQuote>): number | null {
  return state.status === "success" ? state.quote.last : null;
}

describe("useQuote", () => {
  afterEach(() => vi.restoreAllMocks());

  it("re-fetches on the poll interval and updates the quote in place", async () => {
    let n = 100;
    const fetchMock = vi.fn(() =>
      Promise.resolve({ ok: true, json: async () => quoteBody(n++) }),
    );
    vi.stubGlobal("fetch", fetchMock);

    // Tiny interval + real timers keeps this deterministic without fake-timer
    // microtask juggling.
    const { result } = renderHook(() => useQuote("AAPL", 20));

    await waitFor(() => expect(currentLast(result.current)).not.toBeNull());
    const first = currentLast(result.current)!;
    // A later poll must produce a fresher (higher) value in place.
    await waitFor(() =>
      expect(currentLast(result.current)!).toBeGreaterThan(first),
    );
    expect(fetchMock.mock.calls.length).toBeGreaterThanOrEqual(2);
  });

  it("keeps the last good quote when a background poll fails", async () => {
    let call = 0;
    const fetchMock = vi.fn(() => {
      call++;
      if (call === 1) {
        return Promise.resolve({ ok: true, json: async () => quoteBody(100) });
      }
      return Promise.resolve({ ok: false, status: 500, json: async () => ({}) });
    });
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useQuote("AAPL", 20));

    await waitFor(() => expect(currentLast(result.current)).toBe(100));
    // Let several failing polls run; the good quote must remain on screen.
    await waitFor(() => expect(fetchMock.mock.calls.length).toBeGreaterThan(2));
    expect(result.current.status).toBe("success");
    expect(currentLast(result.current)).toBe(100);
  });

  it("surfaces an error when the initial load fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );

    const { result } = renderHook(() => useQuote("ZZZZ", 0));

    await waitFor(() =>
      expect(result.current).toEqual({
        status: "error",
        message: "No data for ZZZZ",
      }),
    );
  });

  it("goes idle for a null symbol without fetching", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const { result } = renderHook(() => useQuote(null));
    expect(result.current).toEqual({ status: "idle" });
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
