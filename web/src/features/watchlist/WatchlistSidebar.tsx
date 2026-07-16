import { useState, type FormEvent } from "react";
import { api } from "../../lib/api";
import type { WatchlistsState } from "./useWatchlists";
import "./Watchlist.css";

/**
 * WatchlistSidebar lists watchlists and lets the user create, select, and delete
 * them. The list state and reload are owned by the parent so symbol-count
 * changes made in the grid stay in sync.
 */
export function WatchlistSidebar({
  state,
  selectedId,
  onSelect,
  onReload,
}: {
  state: WatchlistsState;
  selectedId: string | null;
  onSelect: (id: string | null) => void;
  onReload: () => void;
}) {
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);

  async function create(e: FormEvent) {
    e.preventDefault();
    const n = name.trim();
    if (!n || busy) return;
    setBusy(true);
    try {
      const { id } = await api.watchlists.create(n);
      setName("");
      setCreating(false);
      onReload();
      onSelect(id);
    } catch {
      // Leave the form open so the user can retry.
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    try {
      await api.watchlists.remove(id);
      if (selectedId === id) onSelect(null);
      onReload();
    } catch {
      /* ignore; a reload will resync */
    }
  }

  return (
    <aside className="wl-sidebar">
      <div className="wl-sidebar__head">
        <span>WATCHLISTS</span>
        <button
          type="button"
          className="wl-add-btn"
          aria-label="new watchlist"
          onClick={() => setCreating((v) => !v)}
        >
          +
        </button>
      </div>

      {creating && (
        <form className="wl-new" onSubmit={create}>
          <input
            className="wl-new__input"
            autoFocus
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="name…"
            aria-label="new watchlist name"
            onKeyDown={(e) => e.key === "Escape" && setCreating(false)}
          />
        </form>
      )}

      {state.status === "loading" && <p className="wl-msg">loading…</p>}
      {state.status === "error" && <p className="wl-msg wl-msg--err">failed to load</p>}
      {state.status === "success" &&
        (state.items.length === 0 ? (
          <p className="wl-msg">no watchlists yet</p>
        ) : (
          <ul className="wl-list">
            {state.items.map((w) => (
              <li
                key={w.id}
                className={`wl-item${w.id === selectedId ? " wl-item--active" : ""}`}
              >
                <button
                  type="button"
                  className="wl-item__name"
                  aria-pressed={w.id === selectedId}
                  onClick={() => onSelect(w.id)}
                >
                  {w.name}
                  <span className="wl-item__count">{w.count}</span>
                </button>
                <button
                  type="button"
                  className="wl-item__del"
                  aria-label={`delete ${w.name}`}
                  onClick={() => remove(w.id)}
                >
                  ×
                </button>
              </li>
            ))}
          </ul>
        ))}
    </aside>
  );
}
