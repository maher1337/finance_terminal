import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { WatchlistSidebar } from "./WatchlistSidebar";
import type { WatchlistsState } from "./useWatchlists";
import { api } from "../../lib/api";

const success: WatchlistsState = {
  status: "success",
  items: [
    { id: "a", name: "Tech", count: 3 },
    { id: "b", name: "Energy", count: 1 },
  ],
};

describe("<WatchlistSidebar />", () => {
  afterEach(() => vi.restoreAllMocks());

  it("renders watchlists with counts and marks the selected one", () => {
    render(
      <WatchlistSidebar state={success} selectedId="b" onSelect={vi.fn()} onReload={vi.fn()} />,
    );
    expect(screen.getByRole("button", { name: /^Tech/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /^Energy/ })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
  });

  it("selects a watchlist on click", () => {
    const onSelect = vi.fn();
    render(
      <WatchlistSidebar state={success} selectedId={null} onSelect={onSelect} onReload={vi.fn()} />,
    );
    fireEvent.click(screen.getByRole("button", { name: /^Tech/ }));
    expect(onSelect).toHaveBeenCalledWith("a");
  });

  it("creates a watchlist, then reloads and selects it", async () => {
    const createSpy = vi
      .spyOn(api.watchlists, "create")
      .mockResolvedValue({ id: "new-id" });
    const onSelect = vi.fn();
    const onReload = vi.fn();
    render(
      <WatchlistSidebar state={success} selectedId={null} onSelect={onSelect} onReload={onReload} />,
    );

    fireEvent.click(screen.getByRole("button", { name: "new watchlist" }));
    const input = screen.getByLabelText("new watchlist name");
    fireEvent.change(input, { target: { value: "Semis" } });
    fireEvent.submit(input.closest("form")!);

    await waitFor(() => expect(createSpy).toHaveBeenCalledWith("Semis"));
    expect(onReload).toHaveBeenCalled();
    expect(onSelect).toHaveBeenCalledWith("new-id");
  });

  it("deletes a watchlist and clears selection when it was selected", async () => {
    const removeSpy = vi.spyOn(api.watchlists, "remove").mockResolvedValue();
    const onSelect = vi.fn();
    const onReload = vi.fn();
    render(
      <WatchlistSidebar state={success} selectedId="a" onSelect={onSelect} onReload={onReload} />,
    );

    fireEvent.click(screen.getByRole("button", { name: "delete Tech" }));

    await waitFor(() => expect(removeSpy).toHaveBeenCalledWith("a"));
    expect(onSelect).toHaveBeenCalledWith(null);
    expect(onReload).toHaveBeenCalled();
  });
});
