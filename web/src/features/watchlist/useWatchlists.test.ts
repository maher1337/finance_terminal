import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { useWatchlists } from "./useWatchlists";
import { api } from "../../lib/api";

describe("useWatchlists", () => {
  afterEach(() => vi.restoreAllMocks());

  it("loads summaries and refetches on reload", async () => {
    const spy = vi
      .spyOn(api.watchlists, "list")
      .mockResolvedValueOnce([{ id: "a", name: "Tech", count: 2 }])
      .mockResolvedValueOnce([
        { id: "a", name: "Tech", count: 2 },
        { id: "b", name: "Energy", count: 0 },
      ]);

    const { result } = renderHook(() => useWatchlists());

    await waitFor(() => expect(result.current.state.status).toBe("success"));
    if (result.current.state.status === "success") {
      expect(result.current.state.items).toHaveLength(1);
    }

    act(() => result.current.reload());

    await waitFor(() => {
      if (result.current.state.status !== "success") throw new Error("not loaded");
      expect(result.current.state.items).toHaveLength(2);
    });
    expect(spy).toHaveBeenCalledTimes(2);
  });

  it("reports an error when the list fails", async () => {
    vi.spyOn(api.watchlists, "list").mockRejectedValue(new Error("boom"));
    const { result } = renderHook(() => useWatchlists());
    await waitFor(() => expect(result.current.state.status).toBe("error"));
  });
});
