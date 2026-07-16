import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { WatchlistGrid } from "./WatchlistGrid";
import { api, type WatchlistView } from "../../lib/api";

function view(items: WatchlistView["items"]): WatchlistView {
  return { id: "wl-1", name: "Tech", items };
}

const twoItems = view([
  {
    symbol: "AAPL",
    last: 150.25,
    prevClose: 148,
    change: 2.25,
    changePercent: 1.52,
    volume: 1000,
    time: "2026-07-01T18:00:00Z",
    quoteOk: true,
  },
  {
    symbol: "MSFT",
    last: 400,
    prevClose: 410,
    change: -10,
    changePercent: -2.44,
    volume: 2000,
    time: "2026-07-01T18:00:00Z",
    quoteOk: true,
  },
]);

describe("<WatchlistGrid />", () => {
  afterEach(() => vi.restoreAllMocks());

  it("renders the watchlist name and its items with quotes", async () => {
    vi.spyOn(api.watchlists, "get").mockResolvedValue(twoItems);
    render(
      <WatchlistGrid
        watchlistId="wl-1"
        activeSymbol={null}
        onSelectSymbol={vi.fn()}
        onItemsChanged={vi.fn()}
      />,
    );

    expect(await screen.findByText("AAPL")).toBeInTheDocument();
    expect(screen.getByText("MSFT")).toBeInTheDocument();
    expect(screen.getByText("150.25")).toBeInTheDocument();
    expect(screen.getByText("+1.52%")).toBeInTheDocument();
    expect(screen.getByText("-2.44%")).toBeInTheDocument();
  });

  it("loads a symbol when a row is clicked", async () => {
    vi.spyOn(api.watchlists, "get").mockResolvedValue(twoItems);
    const onSelectSymbol = vi.fn();
    render(
      <WatchlistGrid
        watchlistId="wl-1"
        activeSymbol={null}
        onSelectSymbol={onSelectSymbol}
        onItemsChanged={vi.fn()}
      />,
    );

    fireEvent.click(await screen.findByText("AAPL"));
    expect(onSelectSymbol).toHaveBeenCalledWith("AAPL");
  });

  it("adds a symbol, then reloads and notifies the parent", async () => {
    vi.spyOn(api.watchlists, "get").mockResolvedValue(view([]));
    const addSpy = vi.spyOn(api.watchlists, "addItem").mockResolvedValue();
    const onItemsChanged = vi.fn();
    render(
      <WatchlistGrid
        watchlistId="wl-1"
        activeSymbol={null}
        onSelectSymbol={vi.fn()}
        onItemsChanged={onItemsChanged}
      />,
    );
    await screen.findByText(/empty/);

    const input = screen.getByLabelText("add symbol to watchlist");
    fireEvent.change(input, { target: { value: "nvda" } });
    fireEvent.submit(input.closest("form")!);

    await waitFor(() => expect(addSpy).toHaveBeenCalledWith("wl-1", "NVDA"));
    expect(onItemsChanged).toHaveBeenCalled();
  });

  it("removes a symbol without triggering row selection", async () => {
    vi.spyOn(api.watchlists, "get").mockResolvedValue(twoItems);
    const removeSpy = vi.spyOn(api.watchlists, "removeItem").mockResolvedValue();
    const onSelectSymbol = vi.fn();
    render(
      <WatchlistGrid
        watchlistId="wl-1"
        activeSymbol={null}
        onSelectSymbol={onSelectSymbol}
        onItemsChanged={vi.fn()}
      />,
    );

    fireEvent.click(await screen.findByRole("button", { name: "remove AAPL" }));

    await waitFor(() => expect(removeSpy).toHaveBeenCalledWith("wl-1", "AAPL"));
    // The row's onClick must not fire when the remove button is clicked.
    expect(onSelectSymbol).not.toHaveBeenCalled();
  });
});
