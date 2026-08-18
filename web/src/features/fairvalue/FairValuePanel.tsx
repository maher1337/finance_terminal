import { useFairValue } from "./useFairValue";
import { direction, formatPercent, formatPrice } from "../quote/format";
import type { FairValueModel, FairValueResult } from "../../lib/api";
import "./FairValuePanel.css";

/** Display labels for the backend model tokens. */
const MODEL_LABELS: Record<FairValueModel["model"], string> = {
  graham: "GRAHAM NUMBER",
  pe_multiple: "P/E MULTIPLE",
  dcf: "DCF (FCF)",
};

const VERDICT_LABELS: Record<FairValueResult["verdict"], string> = {
  undervalued: "UNDERVALUED",
  fairly_valued: "FAIRLY VALUED",
  overvalued: "OVERVALUED",
};

/**
 * FairValuePanel renders the multi-model fair-value assessment for a symbol:
 * one row per applicable model with its upside vs the last price, the blended
 * range, and the inputs every estimate was computed from — nothing is a black
 * box.
 */
export function FairValuePanel({ symbol }: { symbol: string }) {
  const state = useFairValue(symbol);

  switch (state.status) {
    case "idle":
      return null;
    case "loading":
      return <div className="fv fv--msg">valuing {symbol}…</div>;
    case "error":
      return <div className="fv fv--err">{state.message}</div>;
    case "success":
      return <FairValueBody assessment={state.assessment} />;
  }
}

function FairValueBody({ assessment }: { assessment: FairValueResult }) {
  const { models, verdict, inputs, assumptions, source } = assessment;
  const isStub = source === "stub";
  return (
    <section className="fv" data-testid="fairvalue-body">
      <header className="fv__head">
        <span className="fv__title">FAIR VALUE</span>
        {isStub && (
          <span className="fv__stub" title="Synthetic development data — not real fundamentals">
            ⚠ STUB DATA
          </span>
        )}
        <span className={`fv__verdict fv__verdict--${verdict}`}>
          {VERDICT_LABELS[verdict]}
        </span>
      </header>

      <table className="fv__models">
        <tbody>
          {models.map((m) => (
            <tr key={m.model}>
              <td className="fv__model-label">{MODEL_LABELS[m.model]}</td>
              <td className="fv__model-value">{formatPrice(m.fairValue)}</td>
              <td
                className={`fv__model-upside fv__model-upside--${direction(m.upsidePercent)}`}
              >
                {formatPercent(m.upsidePercent)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <div className="fv__range">
        <span className="fv__range-label">RANGE</span>
        <span className="fv__range-value">
          {formatPrice(assessment.rangeLow)} – {formatPrice(assessment.rangeHigh)}
        </span>
        <span className="fv__range-label">MID</span>
        <span className="fv__range-value">{formatPrice(assessment.rangeMid)}</span>
        <span className="fv__range-label">LAST</span>
        <span className="fv__range-value">{formatPrice(assessment.last)}</span>
      </div>

      <p className="fv__inputs">
        EPS {formatPrice(inputs.eps)} · BVPS {formatPrice(inputs.bookValuePerShare)} ·
        FCF/SH {formatPrice(inputs.freeCashFlowPerShare)} · GROWTH{" "}
        {inputs.epsGrowth5y.toFixed(1)}%/YR · DISC{" "}
        {(assumptions.discountRate * 100).toFixed(1)}% · {assumptions.horizonYears}Y
        HORIZON · SRC {source.toUpperCase()} — model estimates, not advice
      </p>
    </section>
  );
}
