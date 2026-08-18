import { afterEach, describe, expect, it, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { useFairValue } from "./useFairValue";
import type { FairValueResult } from "../../lib/api";

function assessmentBody(symbol = "AAPL"): FairValueResult {
  return {
    symbol,
    last: 100,
    models: [
      { model: "graham", fairValue: 90, upsidePercent: -10 },
      { model: "pe_multiple", fairValue: 147, upsidePercent: 47 },
    ],
    rangeLow: 90,
    rangeMid: 118.5,
    rangeHigh: 147,
    verdict: "undervalued",
    inputs: { eps: 6, bookValuePerShare: 4, freeCashFlowPerShare: 7, epsGrowth5y: 8 },
    assumptions: { discountRate: 0.09, terminalGrowth: 0.025, horizonYears: 5 },
    asOf: "2026-08-01T00:00:00Z",
    source: "finnhub",
  };
}

describe("useFairValue", () => {
  afterEach(() => vi.restoreAllMocks());

  it("fetches the assessment for a symbol", async () => {
    const fetchMock = vi.fn(() =>
      Promise.resolve({ ok: true, json: async () => assessmentBody() }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useFairValue("AAPL"));

    await waitFor(() => expect(result.current.status).toBe("success"));
    const state = result.current;
    if (state.status !== "success") throw new Error("unreachable");
    expect(state.assessment.verdict).toBe("undervalued");
    expect(state.assessment.models).toHaveLength(2);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/fairvalue/AAPL",
      expect.anything(),
    );
  });

  it("refetches when the symbol changes", async () => {
    const fetchMock = vi.fn((path: string) =>
      Promise.resolve({
        ok: true,
        json: async () => assessmentBody(path.split("/").pop()!),
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const { result, rerender } = renderHook(
      ({ symbol }: { symbol: string }) => useFairValue(symbol),
      { initialProps: { symbol: "AAPL" } },
    );
    await waitFor(() => expect(result.current.status).toBe("success"));

    rerender({ symbol: "MSFT" });
    await waitFor(() => {
      const state = result.current;
      expect(state.status === "success" && state.assessment.symbol).toBe("MSFT");
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("surfaces a specific message when fundamentals are insufficient", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 422, json: async () => ({}) }),
    );

    const { result } = renderHook(() => useFairValue("ZZZZ"));

    await waitFor(() =>
      expect(result.current).toEqual({
        status: "error",
        message: "Not enough fundamentals to value ZZZZ",
      }),
    );
  });

  it("goes idle for a null symbol without fetching", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const { result } = renderHook(() => useFairValue(null));
    expect(result.current).toEqual({ status: "idle" });
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
