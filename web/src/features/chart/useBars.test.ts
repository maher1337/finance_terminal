import { afterEach, describe, expect, it, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import type { Range } from "../../lib/api";
import { useBars } from "./useBars";

function barsPayload(range: string) {
  return {
    symbol: "AAPL",
    range,
    interval: range === "1D" ? "5min" : "1d",
    bars: [
      { time: "2026-07-01T00:00:00Z", open: 100, high: 102, low: 99, close: 101, volume: 1000 },
    ],
  };
}

describe("useBars", () => {
  afterEach(() => vi.restoreAllMocks());

  it("is idle with no symbol and does not fetch", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const { result } = renderHook(() => useBars(null, "1M"));
    expect(result.current).toEqual({ status: "idle" });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("fetches the series for the symbol and range", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: true, json: async () => barsPayload("1M") }),
    );

    const { result } = renderHook(() => useBars("AAPL", "1M"));

    await waitFor(() => expect(result.current.status).toBe("success"));
    if (result.current.status === "success") {
      expect(result.current.data.bars).toHaveLength(1);
    }
  });

  it("refetches when the range changes", async () => {
    const fetchMock = vi.fn((url: string) => {
      const range = url.includes("range=1Y") ? "1Y" : "1M";
      return Promise.resolve({ ok: true, json: async () => barsPayload(range) });
    });
    vi.stubGlobal("fetch", fetchMock);

    const { result, rerender } = renderHook(
      ({ range }: { range: Range }) => useBars("AAPL", range),
      { initialProps: { range: "1M" } },
    );

    await waitFor(() =>
      expect(result.current.status === "success" && result.current.data.range).toBe("1M"),
    );

    rerender({ range: "1Y" });

    await waitFor(() =>
      expect(result.current.status === "success" && result.current.data.range).toBe("1Y"),
    );
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("surfaces a 404 as a friendly message", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );
    const { result } = renderHook(() => useBars("ZZZZ", "1M"));
    await waitFor(() =>
      expect(result.current).toEqual({
        status: "error",
        message: "No history for ZZZZ",
      }),
    );
  });
});
