import { useEffect, useRef, useState } from "react";
import {
  CandlestickSeries,
  ColorType,
  CrosshairMode,
  LineSeries,
  createChart,
  type IChartApi,
  type ISeriesApi,
  type UTCTimestamp,
} from "lightweight-charts";
import { RANGES, type Range } from "../../lib/api";
import { useBars } from "./useBars";
import "./ChartPanel.css";

type ChartType = "candles" | "line";

// Palette pulled from styles/global.css tokens — the canvas can't read CSS vars,
// so the terminal's colors are mirrored here.
const COLORS = {
  up: "#3fb950",
  down: "#f85149",
  line: "#4da3ff",
  grid: "#161d28",
  border: "#1f2733",
  text: "#6b7785",
};

/**
 * ChartPanel renders an auto-refreshing-on-demand price chart for a symbol,
 * with a range selector (1D…5Y) and a candles/line toggle. The chart itself is
 * drawn by lightweight-charts; React owns the toolbar, data fetching, and the
 * chart lifecycle.
 */
export function ChartPanel({ symbol }: { symbol: string }) {
  const [range, setRange] = useState<Range>("1M");
  const [type, setType] = useState<ChartType>("candles");
  const state = useBars(symbol, range);

  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  const seriesRef = useRef<ISeriesApi<"Candlestick" | "Line"> | null>(null);

  // Create the chart once, on mount.
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;
    const chart = createChart(el, {
      autoSize: true,
      layout: {
        background: { type: ColorType.Solid, color: "transparent" },
        textColor: COLORS.text,
        fontFamily: "inherit",
      },
      grid: {
        vertLines: { color: COLORS.grid },
        horzLines: { color: COLORS.grid },
      },
      rightPriceScale: { borderColor: COLORS.border },
      timeScale: {
        borderColor: COLORS.border,
        timeVisible: true,
        secondsVisible: false,
      },
      crosshair: { mode: CrosshairMode.Normal },
    });
    chartRef.current = chart;
    return () => {
      chart.remove();
      chartRef.current = null;
      seriesRef.current = null;
    };
  }, []);

  // (Re)build the series whenever the chart type changes, then (re)apply data
  // whenever the type or the fetched series changes.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;

    if (seriesRef.current) {
      chart.removeSeries(seriesRef.current);
      seriesRef.current = null;
    }
    seriesRef.current =
      type === "candles"
        ? chart.addSeries(CandlestickSeries, {
            upColor: COLORS.up,
            downColor: COLORS.down,
            borderVisible: false,
            wickUpColor: COLORS.up,
            wickDownColor: COLORS.down,
          })
        : chart.addSeries(LineSeries, { color: COLORS.line, lineWidth: 2 });

    const series = seriesRef.current;
    if (state.status === "success") {
      const bars = state.data.bars;
      if (type === "candles") {
        series.setData(
          bars.map((b) => ({
            time: toTime(b.time),
            open: b.open,
            high: b.high,
            low: b.low,
            close: b.close,
          })),
        );
      } else {
        series.setData(bars.map((b) => ({ time: toTime(b.time), value: b.close })));
      }
      chart.timeScale().fitContent();
    }
  }, [type, state]);

  return (
    <div className="chart">
      <div className="chart__toolbar">
        <div className="chart__group" role="group" aria-label="range">
          {RANGES.map((r) => (
            <button
              key={r}
              type="button"
              className={`chart__btn${r === range ? " chart__btn--active" : ""}`}
              aria-pressed={r === range}
              onClick={() => setRange(r)}
            >
              {r}
            </button>
          ))}
        </div>
        <div className="chart__group" role="group" aria-label="chart type">
          {(["candles", "line"] as const).map((t) => (
            <button
              key={t}
              type="button"
              className={`chart__btn${t === type ? " chart__btn--active" : ""}`}
              aria-pressed={t === type}
              onClick={() => setType(t)}
            >
              {t}
            </button>
          ))}
        </div>
      </div>

      <div className="chart__canvas" ref={containerRef} data-testid="chart-canvas" />

      {state.status === "loading" && (
        <p className="chart__msg">loading {symbol} history…</p>
      )}
      {state.status === "error" && (
        <p className="chart__msg chart__msg--err">{state.message}</p>
      )}
      {state.status === "success" && state.data.bars.length === 0 && (
        <p className="chart__msg">no history for {symbol}</p>
      )}
    </div>
  );
}

/** Converts an RFC3339 timestamp to the UNIX-seconds value lightweight-charts
 *  uses, kept consistent across intraday and daily series. */
function toTime(rfc3339: string): UTCTimestamp {
  return Math.floor(Date.parse(rfc3339) / 1000) as UTCTimestamp;
}
