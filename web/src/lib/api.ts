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

export const api = {
  /** Runs the backend Ping query (health of the system + market-data provider). */
  ping(signal?: AbortSignal): Promise<PingResult> {
    return getJSON<PingResult>("/api/ping", signal);
  },

  /** Fetches the latest quote for a symbol. */
  quote(symbol: string, signal?: AbortSignal): Promise<QuoteResult> {
    return getJSON<QuoteResult>(`/api/quote/${encodeURIComponent(symbol)}`, signal);
  },
};
