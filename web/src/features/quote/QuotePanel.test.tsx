import { afterEach, describe, expect, it, vi } from "vitest";
import { act, render, screen, waitFor } from "@testing-library/react";
import { QuotePanel } from "./QuotePanel";

function mockQuote(overrides: Record<string, unknown> = {}) {
  return {
    symbol: "AAPL",
    last: 150.25,
    prevClose: 148,
    change: 2.25,
    changePercent: 1.52,
    volume: 1234567,
    time: "2026-06-30T18:00:00Z",
    ...overrides,
  };
}

describe("<QuotePanel />", () => {
  afterEach(() => vi.restoreAllMocks());

  it("renders the quote on success", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: true, json: async () => mockQuote() }),
    );

    render(<QuotePanel symbol="AAPL" />);

    await waitFor(() => expect(screen.getByTestId("quote-body")).toBeInTheDocument());
    expect(screen.getByText("AAPL")).toBeInTheDocument();
    expect(screen.getByText("150.25")).toBeInTheDocument();
    expect(screen.getByText(/\+2\.25/)).toBeInTheDocument();
    expect(screen.getByText(/\+1\.52%/)).toBeInTheDocument();
    expect(screen.getByText("1.23M")).toBeInTheDocument();
  });

  it("shows a friendly message for an unknown symbol (404)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );

    render(<QuotePanel symbol="ZZZZ" />);

    await waitFor(() =>
      expect(screen.getByText(/No data for ZZZZ/)).toBeInTheDocument(),
    );
  });

  it("shows a loading state first", () => {
    vi.stubGlobal("fetch", vi.fn().mockReturnValue(new Promise(() => {})));
    render(<QuotePanel symbol="AAPL" />);
    expect(screen.getByText(/loading AAPL/)).toBeInTheDocument();
  });

  it("marks the quote stale after it ages past the threshold", async () => {
    vi.useFakeTimers();
    try {
      vi.stubGlobal(
        "fetch",
        vi.fn().mockResolvedValue({ ok: true, json: async () => mockQuote() }),
      );

      // pollMs=0 disables refresh so updatedAt stays fixed and only the age clock moves.
      render(<QuotePanel symbol="AAPL" pollMs={0} />);

      // Flush the initial load's fetch/json microtasks under fake timers.
      await act(async () => {
        await vi.advanceTimersByTimeAsync(1);
      });

      const age = screen.getByTestId("quote-age");
      expect(age.className).not.toContain("stale");

      // pollMs=0 -> stale threshold is 20s; advance past it.
      await act(async () => {
        await vi.advanceTimersByTimeAsync(21_000);
      });

      expect(screen.getByTestId("quote-age").className).toContain("stale");
      expect(screen.getByTestId("quote-age").textContent).toContain("⚠");
    } finally {
      vi.useRealTimers();
    }
  });
});
