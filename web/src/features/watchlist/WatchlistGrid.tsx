import { useState, type FormEvent } from "react";
import { api } from "../../lib/api";
import { direction, formatPercent, formatPrice } from "../quote/format";
import { useWatchlist } from "./useWatchlist";
import "./Watchlist.css";

/**
 * WatchlistGrid shows a selected watchlist's symbols with live quotes. Rows are
 * clickable (load the symbol into the main view), symbols can be added/removed,
 * and quotes refresh on the hook's poll. Mutations reload the grid and notify
 * the parent so the sidebar's counts stay current.
 */
export function WatchlistGrid({
  watchlistId,
  activeSymbol,
  onSelectSymbol,
  onItemsChanged,
}: {
  watchlistId: string;
  activeSymbol: string | null;
  onSelectSymbol: (symbol: string) => void;
  onItemsChanged: () => void;
}) {
  const { state, reload } = useWatchlist(watchlistId);
  const [symbol, setSymbol] = useState("");
  const [busy, setBusy] = useState(false);

  async function add(e: FormEvent) {
    e.preventDefault();
    const s = symbol.trim().toUpperCase();
    if (!s || busy) return;
    setBusy(true);
    try {
      await api.watchlists.addItem(watchlistId, s);
      setSymbol("");
      reload();
      onItemsChanged();
    } catch {
      /* keep input for retry */
    } finally {
      setBusy(false);
    }
  }

  async function remove(sym: string) {
    try {
      await api.watchlists.removeItem(watchlistId, sym);
      reload();
      onItemsChanged();
    } catch {
      /* a poll/reload will resync */
    }
  }

  return (
    <section className="wl-grid" aria-label="watchlist">
      <header className="wl-grid__head">
        <h2 className="wl-grid__title">
          {state.status === "success" ? state.view.name : "Watchlist"}
        </h2>
        <form className="wl-grid__add" onSubmit={add}>
          <input
            className="wl-grid__add-input"
            value={symbol}
            onChange={(e) => setSymbol(e.target.value)}
            placeholder="+ symbol"
            aria-label="add symbol to watchlist"
          />
        </form>
      </header>

      {state.status === "loading" && <p className="wl-msg">loading…</p>}
      {state.status === "error" && <p className="wl-msg wl-msg--err">failed to load</p>}
      {state.status === "success" &&
        (state.view.items.length === 0 ? (
          <p className="wl-msg">empty — add a symbol above</p>
        ) : (
          <table className="wl-table">
            <thead>
              <tr>
                <th className="wl-th">SYMBOL</th>
                <th className="wl-th wl-num">LAST</th>
                <th className="wl-th wl-num">CHG%</th>
                <th className="wl-th" aria-label="remove" />
              </tr>
            </thead>
            <tbody>
              {state.view.items.map((it) => {
                const dir = direction(it.change);
                return (
                  <tr
                    key={it.symbol}
                    className={`wl-row${it.symbol === activeSymbol ? " wl-row--active" : ""}`}
                    onClick={() => onSelectSymbol(it.symbol)}
                  >
                    <td className="wl-sym">{it.symbol}</td>
                    <td className="wl-num">{it.quoteOk ? formatPrice(it.last) : "—"}</td>
                    <td className={`wl-num wl-chg--${dir}`}>
                      {it.quoteOk ? formatPercent(it.changePercent) : "—"}
                    </td>
                    <td className="wl-num">
                      <button
                        type="button"
                        className="wl-row__del"
                        aria-label={`remove ${it.symbol}`}
                        onClick={(e) => {
                          e.stopPropagation();
                          void remove(it.symbol);
                        }}
                      >
                        ×
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        ))}
    </section>
  );
}
