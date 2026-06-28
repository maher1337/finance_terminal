import { useEffect, useState } from "react";
import { api } from "./lib/api";
import "./App.css";

type ConnState =
  | { kind: "loading" }
  | { kind: "ok"; provider: string }
  | { kind: "error" };

/**
 * App is the terminal shell: a top status bar, a command bar placeholder, and an
 * empty workspace. Real panels arrive in later phases; Phase 0 proves the shell
 * renders and the backend round-trips via the Ping query.
 */
export default function App() {
  const [conn, setConn] = useState<ConnState>({ kind: "loading" });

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

  return (
    <div className="terminal">
      <header className="statusbar">
        <span className="brand">FINANCE&nbsp;TERMINAL</span>
        <ConnBadge conn={conn} />
      </header>

      <div className="cmdbar">
        <span className="prompt">{">"}</span>
        <input
          className="cmdinput"
          placeholder="enter a ticker or command…"
          aria-label="command"
          disabled
        />
      </div>

      <main className="workspace">
        <p className="placeholder">No panels yet — Phase 1 brings quotes.</p>
      </main>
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
