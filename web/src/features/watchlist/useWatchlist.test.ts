import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { useWatchlist } from "./useWatchlist";
import { api, type WatchlistView } from "../../lib/api";

const view: WatchlistView = { id: "wl-1", name: "Tech", items: [] };

describe("useWatchlist", () => {
  afterEach(() => vi.restoreAllMocks());

  it("is idle with no id and does not fetch", () => {
    const spy = vi.spyOn(api.watchlists, "get");
    const { result } = renderHook(() => useWatchlist(null));
    expect(result.current.state).toEqual({ status: "idle" });
    expect(spy).not.toHaveBeenCalled();
  });

  it("loads the watchlist and refetches on reload", async () => {
    const spy = vi.spyOn(api.watchlists, "get").mockResolvedValue(view);
    // pollMs=0 disables the interval so the test only sees explicit fetches.
    const { result } = renderHook(() => useWatchlist("wl-1", 0));

    await waitFor(() => expect(result.current.state.status).toBe("success"));
    expect(spy).toHaveBeenCalledTimes(1);

    act(() => result.current.reload());
    await waitFor(() => expect(spy).toHaveBeenCalledTimes(2));
  });

  it("reports an error when the fetch fails", async () => {
    vi.spyOn(api.watchlists, "get").mockRejectedValue(new Error("boom"));
    const { result } = renderHook(() => useWatchlist("wl-1", 0));
    await waitFor(() => expect(result.current.state.status).toBe("error"));
  });
});
