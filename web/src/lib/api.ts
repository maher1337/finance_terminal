// Single typed API client. Components never call fetch directly — they go through
// here so request shapes, error handling, and DTO types stay in one place.
// Types mirror the backend query DTOs (server/internal/application/queries).

/** Mirrors queries.PingResult in the Go backend. */
export interface PingResult {
  status: string;
  provider: string;
}

/** Mirrors queries.QuoteResult in the Go backend. */
export interface QuoteResult {
  symbol: string;
  last: number;
  prevClose: number;
  change: number;
  changePercent: number;
  volume: number;
  time: string; // RFC3339
}

/** Mirrors queries.InstrumentResult in the Go backend. */
export interface InstrumentResult {
  symbol: string;
  name: string;
  exchange: string;
}

/** One OHLCV candle. Mirrors queries.BarDTO. */
export interface Bar {
  time: string; // RFC3339
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

/** Mirrors queries.BarsResult in the Go backend. */
export interface BarsResult {
  symbol: string;
  range: string;
  interval: string;
  bars: Bar[];
}

/** Selectable chart ranges, matching the backend range presets. */
export const RANGES = ["1D", "5D", "1M", "6M", "1Y", "5Y"] as const;
export type Range = (typeof RANGES)[number];

/** Mirrors queries.FairValueModel in the Go backend. */
export interface FairValueModel {
  model: "graham" | "pe_multiple" | "dcf";
  fairValue: number;
  upsidePercent: number;
}

/** Mirrors queries.FairValueInputs. */
export interface FairValueInputs {
  eps: number;
  bookValuePerShare: number;
  freeCashFlowPerShare: number;
  epsGrowth5y: number;
}

/** Mirrors queries.FairValueAssumptions. */
export interface FairValueAssumptions {
  discountRate: number;
  terminalGrowth: number;
  horizonYears: number;
}

/** Mirrors queries.FairValueResult in the Go backend. */
export interface FairValueResult {
  symbol: string;
  last: number;
  models: FairValueModel[];
  rangeLow: number;
  rangeMid: number;
  rangeHigh: number;
  verdict: "undervalued" | "fairly_valued" | "overvalued";
  inputs: FairValueInputs;
  assumptions: FairValueAssumptions;
  asOf: string; // RFC3339, empty when unknown
  source: string; // fundamentals vendor, e.g. "finnhub"; "stub" = synthetic
}

/** Mirrors queries.WatchlistSummary. */
export interface WatchlistSummary {
  id: string;
  name: string;
  count: number;
}

/** Mirrors queries.WatchlistItemView. */
export interface WatchlistItem {
  symbol: string;
  last: number;
  prevClose: number;
  change: number;
  changePercent: number;
  volume: number;
  time: string;
  quoteOk: boolean;
}

/** Mirrors queries.WatchlistView. */
export interface WatchlistView {
  id: string;
  name: string;
  items: WatchlistItem[];
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const init: RequestInit = { headers: { Accept: "application/json" } };
  if (signal) {
    init.signal = signal;
  }
  const res = await fetch(path, init);
  if (!res.ok) {
    throw new ApiError(`request to ${path} failed`, res.status);
  }
  return (await res.json()) as T;
}

/** Sends a mutating request (POST/PATCH/DELETE). Returns parsed JSON, or
 *  undefined for a 204 No Content. */
async function send<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = {
    method,
    headers: { "Content-Type": "application/json", Accept: "application/json" },
  };
  if (body !== undefined) {
    init.body = JSON.stringify(body);
  }
  const res = await fetch(path, init);
  if (!res.ok) {
    throw new ApiError(`request to ${path} failed`, res.status);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

export const api = {
  /** Runs the backend Ping query (health of the system + market-data provider). */
  ping(signal?: AbortSignal): Promise<PingResult> {
    return getJSON<PingResult>("/api/ping", signal);
  },

  /** Fetches the latest quote for a symbol. */
  quote(symbol: string, signal?: AbortSignal): Promise<QuoteResult> {
    return getJSON<QuoteResult>(`/api/quote/${encodeURIComponent(symbol)}`, signal);
  },

  /** Searches instruments by symbol or company name. Returns [] for a blank query. */
  search(query: string, signal?: AbortSignal): Promise<InstrumentResult[]> {
    return getJSON<InstrumentResult[]>(
      `/api/search?q=${encodeURIComponent(query)}`,
      signal,
    );
  },

  /** Fetches a historical OHLCV series for a symbol over a range preset. */
  bars(symbol: string, range: Range, signal?: AbortSignal): Promise<BarsResult> {
    return getJSON<BarsResult>(
      `/api/bars/${encodeURIComponent(symbol)}?range=${encodeURIComponent(range)}`,
      signal,
    );
  },

  /** Fetches the fair-value assessment (model estimates + blended range) for a symbol. */
  fairValue(symbol: string, signal?: AbortSignal): Promise<FairValueResult> {
    return getJSON<FairValueResult>(
      `/api/fairvalue/${encodeURIComponent(symbol)}`,
      signal,
    );
  },

  /** Watchlist read + write operations. */
  watchlists: {
    list(signal?: AbortSignal): Promise<WatchlistSummary[]> {
      return getJSON<WatchlistSummary[]>("/api/watchlists", signal);
    },
    get(id: string, signal?: AbortSignal): Promise<WatchlistView> {
      return getJSON<WatchlistView>(`/api/watchlists/${encodeURIComponent(id)}`, signal);
    },
    create(name: string): Promise<{ id: string }> {
      return send<{ id: string }>("POST", "/api/watchlists", { name });
    },
    rename(id: string, name: string): Promise<void> {
      return send<void>("PATCH", `/api/watchlists/${encodeURIComponent(id)}`, { name });
    },
    remove(id: string): Promise<void> {
      return send<void>("DELETE", `/api/watchlists/${encodeURIComponent(id)}`);
    },
    addItem(id: string, symbol: string): Promise<void> {
      return send<void>("POST", `/api/watchlists/${encodeURIComponent(id)}/items`, { symbol });
    },
    removeItem(id: string, symbol: string): Promise<void> {
      return send<void>(
        "DELETE",
        `/api/watchlists/${encodeURIComponent(id)}/items/${encodeURIComponent(symbol)}`,
      );
    },
  },
};
