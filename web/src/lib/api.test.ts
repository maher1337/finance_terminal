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
