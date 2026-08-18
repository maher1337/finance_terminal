import { afterEach, describe, expect, it, vi } from "vitest";
import { api, ApiError } from "./api";

describe("api.ping", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("returns the parsed ping result on success", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ status: "ok", provider: "stub" }),
      }),
    );

    const result = await api.ping();

    expect(result).toEqual({ status: "ok", provider: "stub" });
    expect(fetch).toHaveBeenCalledWith("/api/ping", expect.anything());
  });

  it("throws ApiError with the status on failure", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 503, json: async () => ({}) }),
    );

    await expect(api.ping()).rejects.toMatchObject({
      name: "ApiError",
      status: 503,
    } satisfies Partial<ApiError>);
  });
});

describe("api.quote", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("requests the encoded symbol and returns the quote", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        symbol: "AAPL",
        last: 150.25,
        prevClose: 148,
        change: 2.25,
        changePercent: 1.52,
        volume: 1000,
        time: "2026-06-30T18:00:00Z",
      }),
    });
    vi.stubGlobal("fetch", fetchMock);

    const result = await api.quote("AAPL");

    expect(result.symbol).toBe("AAPL");
    expect(result.last).toBe(150.25);
    expect(fetchMock).toHaveBeenCalledWith("/api/quote/AAPL", expect.anything());
  });

  it("propagates a 404 as ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );

    await expect(api.quote("ZZZZ")).rejects.toMatchObject({ status: 404 });
  });
});

describe("api.fairValue", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("requests the encoded symbol and returns the assessment", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        symbol: "BRK.B",
        last: 100,
        models: [{ model: "graham", fairValue: 90, upsidePercent: -10 }],
        rangeLow: 90,
        rangeMid: 90,
        rangeHigh: 90,
        verdict: "fairly_valued",
        inputs: { eps: 6, bookValuePerShare: 4, freeCashFlowPerShare: 0, epsGrowth5y: 0 },
        assumptions: { discountRate: 0.09, terminalGrowth: 0.025, horizonYears: 5 },
        asOf: "2026-08-01T00:00:00Z",
        source: "finnhub",
      }),
    });
    vi.stubGlobal("fetch", fetchMock);

    const result = await api.fairValue("BRK.B");

    expect(result.verdict).toBe("fairly_valued");
    expect(result.models).toHaveLength(1);
    expect(fetchMock).toHaveBeenCalledWith("/api/fairvalue/BRK.B", expect.anything());
  });

  it("propagates a 422 as ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 422, json: async () => ({}) }),
    );

    await expect(api.fairValue("ZZZZ")).rejects.toMatchObject({ status: 422 });
  });
});

describe("api.search", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("encodes the query and returns the results array", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => [
        { symbol: "AAPL", name: "Apple Inc.", exchange: "NASDAQ" },
      ],
    });
    vi.stubGlobal("fetch", fetchMock);

    const results = await api.search("app le");

    expect(results).toHaveLength(1);
    expect(results[0].symbol).toBe("AAPL");
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/search?q=app%20le",
      expect.anything(),
    );
  });
});

describe("api.bars", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("requests the symbol + range and returns the series", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        symbol: "AAPL",
        range: "1M",
        interval: "1d",
        bars: [
          { time: "2026-07-01T00:00:00Z", open: 100, high: 102, low: 99, close: 101, volume: 1000 },
        ],
      }),
    });
    vi.stubGlobal("fetch", fetchMock);

    const result = await api.bars("AAPL", "1M");

    expect(result.interval).toBe("1d");
    expect(result.bars).toHaveLength(1);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/bars/AAPL?range=1M",
      expect.anything(),
    );
  });

  it("propagates a 404 as ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 404, json: async () => ({}) }),
    );
    await expect(api.bars("ZZZZ", "1M")).rejects.toMatchObject({ status: 404 });
  });
});

describe("api.watchlists", () => {
  afterEach(() => vi.restoreAllMocks());

  it("create POSTs the name and returns the new id", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 201,
      json: async () => ({ id: "wl-123" }),
    });
    vi.stubGlobal("fetch", fetchMock);

    const { id } = await api.watchlists.create("Tech");

    expect(id).toBe("wl-123");
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/watchlists");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({ name: "Tech" });
  });

  it("addItem POSTs the symbol and tolerates 204 (no body)", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 204 });
    vi.stubGlobal("fetch", fetchMock);

    await expect(api.watchlists.addItem("wl-1", "AAPL")).resolves.toBeUndefined();
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/watchlists/wl-1/items");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({ symbol: "AAPL" });
  });

  it("removeItem DELETEs the encoded symbol path", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 204 });
    vi.stubGlobal("fetch", fetchMock);

    await api.watchlists.removeItem("wl-1", "BRK.B");
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/watchlists/wl-1/items/BRK.B");
    expect(init.method).toBe("DELETE");
  });

  it("surfaces a non-ok mutation as ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 409, json: async () => ({}) }),
    );
    await expect(api.watchlists.addItem("wl-1", "AAPL")).rejects.toMatchObject({
      status: 409,
    });
  });
});
