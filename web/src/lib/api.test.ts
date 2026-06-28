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
