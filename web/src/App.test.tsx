import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import App from "./App";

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
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ status: "ok", provider: "stub" }),
      }),
    );

    render(<App />);

    await waitFor(() =>
      expect(screen.getByText(/online · stub/)).toBeInTheDocument(),
    );
  });

  it("shows offline when ping fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 503, json: async () => ({}) }),
    );

    render(<App />);

    await waitFor(() => expect(screen.getByText(/offline/)).toBeInTheDocument());
  });
});
