import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { FairValuePanel } from "./FairValuePanel";
import type { FairValueResult } from "../../lib/api";

function assessmentBody(source = "finnhub"): FairValueResult {
  return {
    symbol: "AAPL",
    last: 100,
    models: [
      { model: "graham", fairValue: 90, upsidePercent: -10 },
      { model: "pe_multiple", fairValue: 147, upsidePercent: 47 },
      { model: "dcf", fairValue: 130.5, upsidePercent: 30.5 },
    ],
    rangeLow: 90,
    rangeMid: 122.5,
    rangeHigh: 147,
    verdict: "undervalued",
    inputs: { eps: 6, bookValuePerShare: 4, freeCashFlowPerShare: 7, epsGrowth5y: 8.1 },
    assumptions: { discountRate: 0.09, terminalGrowth: 0.025, horizonYears: 5 },
    asOf: "2026-08-01T00:00:00Z",
    source,
  };
}

describe("FairValuePanel", () => {
  afterEach(() => vi.restoreAllMocks());

  it("renders every model estimate, the range, the verdict, and the inputs", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: true, json: async () => assessmentBody() }),
    );

    render(<FairValuePanel symbol="AAPL" />);

    await screen.findByTestId("fairvalue-body");
    expect(screen.getByText("UNDERVALUED")).toBeInTheDocument();
    expect(screen.getByText("GRAHAM NUMBER")).toBeInTheDocument();
    expect(screen.getByText("P/E MULTIPLE")).toBeInTheDocument();
    expect(screen.getByText("DCF (FCF)")).toBeInTheDocument();
    expect(screen.getByText("147.00")).toBeInTheDocument();
    expect(screen.getByText("+47.00%")).toBeInTheDocument();
    expect(screen.getByText("90.00 – 147.00")).toBeInTheDocument();
    // Inputs are surfaced so no estimate is a black box.
    expect(screen.getByText(/EPS 6\.00/)).toBeInTheDocument();
    expect(screen.getByText(/GROWTH 8\.1%\/YR/)).toBeInTheDocument();
    expect(screen.getByText(/SRC FINNHUB/)).toBeInTheDocument();
  });

  it("flags synthetic data loudly when the source is the stub", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue({ ok: true, json: async () => assessmentBody("stub") }),
    );

    render(<FairValuePanel symbol="AAPL" />);

    await screen.findByTestId("fairvalue-body");
    expect(screen.getByText("⚠ STUB DATA")).toBeInTheDocument();
    expect(screen.getByText(/SRC STUB/)).toBeInTheDocument();
  });

  it("shows no stub warning for a real vendor", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: true, json: async () => assessmentBody() }),
    );

    render(<FairValuePanel symbol="AAPL" />);

    await screen.findByTestId("fairvalue-body");
    expect(screen.queryByText("⚠ STUB DATA")).not.toBeInTheDocument();
  });

  it("shows the error state", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );

    render(<FairValuePanel symbol="ZZZZ" />);

    expect(await screen.findByText("No fundamentals for ZZZZ")).toBeInTheDocument();
  });

  it("shows a loading state while fetching", () => {
    vi.stubGlobal("fetch", vi.fn(() => new Promise(() => {})));
    render(<FairValuePanel symbol="AAPL" />);
    expect(screen.getByText("valuing AAPL…")).toBeInTheDocument();
  });
});
