import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

// lightweight-charts renders to a canvas that jsdom can't drive, so we mock it
// and assert the panel's behavior (data mapping, series lifecycle) around it.
const setData = vi.fn();
const addSeries = vi.fn(() => ({ setData }));
const removeSeries = vi.fn();
const fitContent = vi.fn();
const remove = vi.fn();

vi.mock("lightweight-charts", () => ({
  createChart: vi.fn(() => ({
    addSeries,
    removeSeries,
    timeScale: () => ({ fitContent }),
    remove,
  })),
  CandlestickSeries: "Candlestick",
  LineSeries: "Line",
  ColorType: { Solid: "solid" },
  CrosshairMode: { Normal: 0 },
}));

import { ChartPanel } from "./ChartPanel";

function barsPayload(range: string) {
  return {
    symbol: "AAPL",
    range,
    interval: range === "1D" ? "5min" : "1d",
    bars: [
      { time: "2026-07-01T00:00:00Z", open: 100, high: 102, low: 99, close: 101, volume: 1000 },
      { time: "2026-07-02T00:00:00Z", open: 101, high: 104, low: 100, close: 103, volume: 1200 },
    ],
  };
}

function routedBars() {
  return vi.fn((url: string) => {
    const m = /range=([0-9A-Za-z]+)/.exec(url);
    const range = m ? m[1] : "1M";
    return Promise.resolve({ ok: true, json: async () => barsPayload(range) });
  });
}

describe("<ChartPanel />", () => {
  afterEach(() => {
    vi.clearAllMocks();
  });

  it("renders the range selector and default 1M is active", () => {
    vi.stubGlobal("fetch", routedBars());
    render(<ChartPanel symbol="AAPL" />);

    for (const r of ["1D", "5D", "1M", "6M", "1Y", "5Y"]) {
      expect(screen.getByRole("button", { name: r })).toBeInTheDocument();
    }
    expect(screen.getByRole("button", { name: "1M" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
  });

  it("feeds fetched candles into the series", async () => {
    vi.stubGlobal("fetch", routedBars());
    render(<ChartPanel symbol="AAPL" />);

    await waitFor(() => expect(setData).toHaveBeenCalled());
    const points = setData.mock.calls.at(-1)![0];
    expect(points).toHaveLength(2);
    expect(points[0]).toMatchObject({ open: 100, high: 102, low: 99, close: 101 });
    // time is mapped to UNIX seconds.
    expect(points[0].time).toBe(Math.floor(Date.parse("2026-07-01T00:00:00Z") / 1000));
  });

  it("refetches when a different range is selected", async () => {
    const fetchMock = routedBars();
    vi.stubGlobal("fetch", fetchMock);
    render(<ChartPanel symbol="AAPL" />);

    await waitFor(() => expect(setData).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "1Y" }));

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        expect.stringContaining("range=1Y"),
        expect.anything(),
      ),
    );
    expect(screen.getByRole("button", { name: "1Y" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
  });

  it("switches to a line series and maps close prices", async () => {
    vi.stubGlobal("fetch", routedBars());
    render(<ChartPanel symbol="AAPL" />);
    await waitFor(() => expect(setData).toHaveBeenCalled());

    fireEvent.click(screen.getByRole("button", { name: "line" }));

    await waitFor(() =>
      expect(addSeries).toHaveBeenCalledWith("Line", expect.anything()),
    );
    const points = setData.mock.calls.at(-1)![0];
    expect(points[0]).toEqual({
      time: Math.floor(Date.parse("2026-07-01T00:00:00Z") / 1000),
      value: 101,
    });
  });

  it("shows an error message when history fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );
    render(<ChartPanel symbol="ZZZZ" />);
    expect(await screen.findByText(/No history for ZZZZ/)).toBeInTheDocument();
  });
});
