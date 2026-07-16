import { afterEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { CommandBar } from "./CommandBar";

function stubSearch(results: Array<{ symbol: string; name: string; exchange: string }>) {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue({ ok: true, json: async () => results }),
  );
}

const APPLES = [
  { symbol: "AAPL", name: "Apple Inc.", exchange: "NASDAQ" },
  { symbol: "AAPB", name: "GraniteShares 2x Long AAPL", exchange: "NASDAQ" },
];

describe("<CommandBar />", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("shows search results as the user types", async () => {
    stubSearch(APPLES);
    render(<CommandBar onSelect={vi.fn()} />);

    fireEvent.change(screen.getByLabelText("command"), {
      target: { value: "aapl" },
    });

    expect(await screen.findByText("Apple Inc.")).toBeInTheDocument();
    expect(screen.getAllByRole("option")).toHaveLength(2);
  });

  it("selects the raw typed symbol on Enter when nothing is highlighted", () => {
    stubSearch([]);
    const onSelect = vi.fn();
    render(<CommandBar onSelect={onSelect} />);

    const input = screen.getByLabelText("command");
    fireEvent.change(input, { target: { value: "msft" } });
    fireEvent.submit(input.closest("form")!);

    expect(onSelect).toHaveBeenCalledWith("MSFT");
  });

  it("selects the highlighted result with arrow keys + Enter", async () => {
    stubSearch(APPLES);
    const onSelect = vi.fn();
    render(<CommandBar onSelect={onSelect} />);

    const input = screen.getByLabelText("command");
    fireEvent.change(input, { target: { value: "aapl" } });
    await screen.findByText("Apple Inc.");

    // Down twice highlights the second result (AAPB), then Enter selects it.
    fireEvent.keyDown(input, { key: "ArrowDown" });
    fireEvent.keyDown(input, { key: "ArrowDown" });
    fireEvent.submit(input.closest("form")!);

    expect(onSelect).toHaveBeenCalledWith("AAPB");
  });

  it("selects a result on click", async () => {
    stubSearch(APPLES);
    const onSelect = vi.fn();
    render(<CommandBar onSelect={onSelect} />);

    fireEvent.change(screen.getByLabelText("command"), {
      target: { value: "aapl" },
    });
    const option = await screen.findByText("Apple Inc.");
    fireEvent.mouseDown(option);

    expect(onSelect).toHaveBeenCalledWith("AAPL");
  });

  it("closes the list on Escape", async () => {
    stubSearch(APPLES);
    render(<CommandBar onSelect={vi.fn()} />);

    const input = screen.getByLabelText("command");
    fireEvent.change(input, { target: { value: "aapl" } });
    await screen.findByText("Apple Inc.");

    fireEvent.keyDown(input, { key: "Escape" });

    await waitFor(() =>
      expect(screen.queryByRole("listbox")).not.toBeInTheDocument(),
    );
  });
});
