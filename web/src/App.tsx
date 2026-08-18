import { useEffect, useState } from "react";
import { api } from "./lib/api";
import { QuotePanel } from "./features/quote/QuotePanel";
import { FairValuePanel } from "./features/fairvalue/FairValuePanel";
import { ChartPanel } from "./features/chart/ChartPanel";
import { CommandBar } from "./features/search/CommandBar";
import { WatchlistSidebar } from "./features/watchlist/WatchlistSidebar";
import { WatchlistGrid } from "./features/watchlist/WatchlistGrid";
import { useWatchlists } from "./features/watchlist/useWatchlists";
import "./App.css";

type ConnState =
  | { kind: "loading" }
  | { kind: "ok"; provider: string }
  | { kind: "error" };

/**
 * App is the terminal shell: a top status bar, a watchlist sidebar, a command
 * bar, and a workspace showing the selected watchlist's grid and the active
 * instrument's quote + chart.
 */
export default function App() {
  const [conn, setConn] = useState<ConnState>({ kind: "loading" });
  const [symbol, setSymbol] = useState<string | null>(null);
  const [watchlistId, setWatchlistId] = useState<string | null>(null);

  // Watchlist list is owned here so the sidebar and grid share one source of
  // truth (counts stay in sync when the grid adds/removes symbols).
  const { state: watchlists, reload: reloadWatchlists } = useWatchlists();

  useEffect(() => {
    const ctrl = new AbortController();
    api
      .ping(ctrl.signal)
      .then((r) => setConn({ kind: "ok", provider: r.provider }))
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === "AbortError") return;
        setConn({ kind: "error" });
      });
    return () => ctrl.abort();
  }, []);

  const nothingSelected = !symbol && !watchlistId;

  return (
    <div className="terminal">
      <header className="statusbar">
        <span className="brand">FINANCE&nbsp;TERMINAL</span>
        <ConnBadge conn={conn} />
      </header>

      <div className="body">
        <WatchlistSidebar
          state={watchlists}
          selectedId={watchlistId}
          onSelect={setWatchlistId}
          onReload={reloadWatchlists}
        />

        <div className="main">
          <CommandBar onSelect={setSymbol} />

          <main className="workspace">
            {watchlistId && (
              <WatchlistGrid
                watchlistId={watchlistId}
                activeSymbol={symbol}
                onSelectSymbol={setSymbol}
                onItemsChanged={reloadWatchlists}
              />
            )}
            {symbol && (
              <>
                <QuotePanel symbol={symbol} />
                <FairValuePanel symbol={symbol} />
                <ChartPanel symbol={symbol} />
              </>
            )}
            {nothingSelected && (
              <p className="placeholder">
                Type a ticker, or pick a watchlist, to get started.
              </p>
            )}
          </main>
        </div>
      </div>
    </div>
  );
}

function ConnBadge({ conn }: { conn: ConnState }) {
  switch (conn.kind) {
    case "loading":
      return <span className="conn conn--dim">connecting…</span>;
    case "ok":
      return (
        <span className="conn conn--ok">
          ● online · {conn.provider}
        </span>
      );
    case "error":
      return <span className="conn conn--err">● offline</span>;
  }
}
