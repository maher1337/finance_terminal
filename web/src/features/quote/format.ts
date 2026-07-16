// Presentation formatting for quote data. Pure functions, unit-tested.

/** Formats a price with two decimals and thousands separators. */
export function formatPrice(n: number): string {
  return n.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

/** Formats a signed change with an explicit +/- prefix. */
export function formatChange(n: number): string {
  const sign = n > 0 ? "+" : "";
  return sign + formatPrice(n);
}

/** Formats a percentage with a sign, e.g. "+1.35%". */
export function formatPercent(n: number): string {
  const sign = n > 0 ? "+" : "";
  return `${sign}${n.toFixed(2)}%`;
}

/** Compact volume formatting: 1_234_567 -> "1.23M". */
export function formatVolume(n: number): string {
  if (n >= 1e9) return `${(n / 1e9).toFixed(2)}B`;
  if (n >= 1e6) return `${(n / 1e6).toFixed(2)}M`;
  if (n >= 1e3) return `${(n / 1e3).toFixed(2)}K`;
  return String(n);
}

/** Human-readable age of the last update, e.g. "just now", "5s ago", "3m ago". */
export function formatAge(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  if (s < 1) return "just now";
  if (s < 60) return `${s}s ago`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ago`;
  return `${Math.floor(m / 60)}h ago`;
}

/** Direction of a change, for color coding. */
export type Direction = "up" | "down" | "flat";

export function direction(change: number): Direction {
  if (change > 0) return "up";
  if (change < 0) return "down";
  return "flat";
}
