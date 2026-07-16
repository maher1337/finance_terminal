import { useState, type FormEvent, type KeyboardEvent } from "react";
import { useSymbolSearch } from "./useSymbolSearch";
import "./CommandBar.css";

/**
 * CommandBar is the terminal's primary navigation: type a ticker or company
 * name and either press Enter on the raw text or pick a live search match.
 * Arrow keys move the highlight, Enter selects it (falling back to the typed
 * text), Escape dismisses the list.
 */
export function CommandBar({ onSelect }: { onSelect: (symbol: string) => void }) {
  const [input, setInput] = useState("");
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);

  const search = useSymbolSearch(open ? input : "");
  const results = search.status === "success" ? search.results : [];

  function choose(symbol: string) {
    const s = symbol.trim().toUpperCase();
    if (!s) return;
    onSelect(s);
    setInput("");
    setOpen(false);
    setActive(-1);
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (active >= 0 && active < results.length) {
      choose(results[active].symbol);
    } else {
      choose(input);
    }
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "ArrowDown" && results.length) {
      e.preventDefault();
      setActive((i) => (i + 1) % results.length);
    } else if (e.key === "ArrowUp" && results.length) {
      e.preventDefault();
      setActive((i) => (i <= 0 ? results.length - 1 : i - 1));
    } else if (e.key === "Escape") {
      setOpen(false);
      setActive(-1);
    }
  }

  const noMatches =
    search.status === "success" && results.length === 0 && input.trim() !== "";
  const showList =
    open && (results.length > 0 || noMatches || search.status === "error");

  return (
    <div className="cmdbar-wrap">
      <form className="cmdbar" onSubmit={onSubmit}>
        <span className="prompt">{">"}</span>
        <input
          className="cmdinput"
          placeholder="search ticker or company (e.g. AAPL, apple)…"
          aria-label="command"
          role="combobox"
          aria-expanded={showList}
          aria-controls="cmd-results"
          autoComplete="off"
          value={input}
          onChange={(e) => {
            setInput(e.target.value);
            setOpen(true);
            setActive(-1);
          }}
          onKeyDown={onKeyDown}
          onFocus={() => input.trim() !== "" && setOpen(true)}
          onBlur={() => setOpen(false)}
          autoFocus
        />
      </form>

      {showList && (
        <ul className="results" id="cmd-results" role="listbox">
          {search.status === "error" && (
            <li className="results__msg">search unavailable</li>
          )}
          {noMatches && <li className="results__msg">no matches</li>}
          {results.map((r, i) => (
            <li
              key={r.symbol}
              role="option"
              aria-selected={i === active}
              className={`result${i === active ? " result--active" : ""}`}
              // onMouseDown (not onClick) so selection happens before the input
              // blur that would otherwise close the list first.
              onMouseDown={(e) => {
                e.preventDefault();
                choose(r.symbol);
              }}
              onMouseEnter={() => setActive(i)}
            >
              <span className="result__symbol">{r.symbol}</span>
              <span className="result__name">{r.name}</span>
              <span className="result__exch">{r.exchange}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
