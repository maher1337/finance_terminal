import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useSymbolSearch } from "./useSymbolSearch";

const AAPL = { symbol: "AAPL", name: "Apple Inc.", exchange: "NASDAQ" };

describe("useSymbolSearch", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.useRealTimers();
  });

  it("stays idle for a blank query without calling fetch", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useSymbolSearch("   "));

    expect(result.current).toEqual({ status: "idle" });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("debounces before searching and returns results", async () => {
    vi.useFakeTimers();
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => [AAPL],
    });
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useSymbolSearch("aapl", 150));

    // Before the debounce elapses, no request has gone out.
    expect(fetchMock).not.toHaveBeenCalled();

    // advanceTimersByTimeAsync fires the debounce timer AND flushes the
    // fetch/json microtasks, so state settles without waitFor (which can't run
    // under fake timers).
    await act(async () => {
      await vi.advanceTimersByTimeAsync(150);
    });

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(result.current).toEqual({ status: "success", results: [AAPL] });
  });

  it("cancels a pending debounce when the query changes", async () => {
    vi.useFakeTimers();
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => [AAPL],
    });
    vi.stubGlobal("fetch", fetchMock);

    const { rerender } = renderHook(({ q }) => useSymbolSearch(q, 150), {
      initialProps: { q: "a" },
    });
    // Change before the first debounce fires — the first timer is cleared.
    rerender({ q: "aa" });
    rerender({ q: "aap" });

    await act(async () => {
      await vi.advanceTimersByTimeAsync(150);
    });

    // Only the final query should have triggered a single request.
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith("/api/search?q=aap", expect.anything());
  });

  it("reports an error when the request fails", async () => {
    vi.useFakeTimers();
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 502, json: async () => ({}) }),
    );

    const { result } = renderHook(() => useSymbolSearch("aapl", 150));

    await act(async () => {
      await vi.advanceTimersByTimeAsync(150);
    });

    expect(result.current).toEqual({ status: "error" });
  });
});
