import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

// lightweight-charts draws to a canvas jsdom can't measure; stub it so mounting
// <App /> (which includes the chart) doesn't crash. Chart behavior itself is
// covered in ChartPanel.test.tsx.
vi.mock("lightweight-charts", () => ({
  createChart: () => ({
    addSeries: () => ({ setData: () => {} }),
    removeSeries: () => {},
    timeScale: () => ({ fitContent: () => {} }),
    remove: () => {},
  }),
  CandlestickSeries: "Candlestick",
  LineSeries: "Line",
  ColorType: { Solid: "solid" },
  CrosshairMode: { Normal: 0 },
}));

import App from "./App";

/** A fetch mock that routes by URL so ping and quote can coexist. */
function routedFetch(routes: Record<string, unknown>) {
  return vi.fn((url: string) => {
    for (const [prefix, body] of Object.entries(routes)) {
      if (url.startsWith(prefix)) {
        return Promise.resolve({ ok: true, json: async () => body });
      }
    }
    return Promise.resolve({ ok: false, status: 404, json: async () => ({}) });
  });
}

describe("<App />", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders the terminal shell", () => {
    vi.stubGlobal("fetch", vi.fn().mockReturnValue(new Promise(() => {})));
    render(<App />);
    expect(screen.getByText(/FINANCE\s+TERMINAL/)).toBeInTheDocument();
    expect(screen.getByLabelText("command")).toBeInTheDocument();
  });

  it("shows the provider as online once ping succeeds", async () => {
    vi.stubGlobal(
      "fetch",
      routedFetch({
        "/api/ping": { status: "ok", provider: "stub" },
        "/api/watchlists": [],
      }),
    );

    render(<App />);

    await waitFor(() =>
      expect(screen.getByText(/online · stub/)).toBeInTheDocument(),
    );
  });

  it("loads a quote when a ticker is entered", async () => {
    vi.stubGlobal(
      "fetch",
      routedFetch({
        "/api/ping": { status: "ok", provider: "stub" },
        "/api/watchlists": [],
        "/api/quote/AAPL": {
          symbol: "AAPL",
          last: 150.25,
          prevClose: 148,
          change: 2.25,
          changePercent: 1.52,
          volume: 1000,
          time: "2026-06-30T18:00:00Z",
        },
      }),
    );

    render(<App />);

    const input = screen.getByLabelText("command");
    fireEvent.change(input, { target: { value: "aapl" } });
    const form = input.closest("form");
    if (!form) throw new Error("command input is not inside a form");
    fireEvent.submit(form);

    await waitFor(() => expect(screen.getByTestId("quote-body")).toBeInTheDocument());
    expect(screen.getByText("AAPL")).toBeInTheDocument();
    expect(screen.getByText("150.25")).toBeInTheDocument();
  });
});
