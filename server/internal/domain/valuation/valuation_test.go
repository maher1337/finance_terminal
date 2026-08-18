package valuation

import (
	"errors"
	"math"
	"testing"
	"time"

	"finance-terminal/server/internal/domain/marketdata"
)

func money(f float64) marketdata.Money { return marketdata.NewMoneyFromFloat(f) }

func ticker(t *testing.T, s string) marketdata.Ticker {
	t.Helper()
	tk, err := marketdata.NewTicker(s)
	if err != nil {
		t.Fatalf("NewTicker(%q): %v", s, err)
	}
	return tk
}

// estimate returns the fair value for a model from a result, failing the test
// when the model was not produced.
func estimate(t *testing.T, r Result, m Model) float64 {
	t.Helper()
	for _, e := range r.Estimates {
		if e.Model == m {
			return e.FairValue.Float64()
		}
	}
	t.Fatalf("model %q missing from estimates %v", m, r.Estimates)
	return 0
}

func TestAssessModels(t *testing.T) {
	f := Fundamentals{
		Ticker:               ticker(t, "AAPL"),
		EPS:                  money(6),
		BookValuePerShare:    money(4),
		FreeCashFlowPerShare: money(7),
		EPSGrowth5Y:          8,
		AsOf:                 time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
	}

	r, err := Assess(f)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}
	if len(r.Estimates) != 3 {
		t.Fatalf("estimates = %d, want 3", len(r.Estimates))
	}

	// Graham number: √(22.5 × 6 × 4) = √540.
	wantGraham := math.Sqrt(22.5 * 6 * 4)
	if got := estimate(t, r, ModelGraham); math.Abs(got-wantGraham) > 0.01 {
		t.Errorf("graham = %v, want %v", got, wantGraham)
	}

	// P/E multiple: 6 × (8.5 + 2×8) = 147.
	if got := estimate(t, r, ModelPEMultiple); math.Abs(got-147) > 0.01 {
		t.Errorf("pe_multiple = %v, want 147", got)
	}

	// DCF: 5 years of 7 growing at 8%, discounted at 9%, plus terminal value.
	wantDCF := 0.0
	proj := 7.0
	for y := 1; y <= 5; y++ {
		proj *= 1.08
		wantDCF += proj / math.Pow(1.09, float64(y))
	}
	wantDCF += proj * 1.025 / (0.09 - 0.025) / math.Pow(1.09, 5)
	if got := estimate(t, r, ModelDCF); math.Abs(got-wantDCF) > 0.01 {
		t.Errorf("dcf = %v, want %v", got, wantDCF)
	}

	if r.AsOf != f.AsOf {
		t.Errorf("AsOf = %v, want %v", r.AsOf, f.AsOf)
	}
}

func TestAssessRange(t *testing.T) {
	f := Fundamentals{
		Ticker:               ticker(t, "MSFT"),
		EPS:                  money(6),
		BookValuePerShare:    money(4),
		FreeCashFlowPerShare: money(7),
		EPSGrowth5Y:          8,
	}
	r, err := Assess(f)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}

	lo, hi, sum := math.Inf(1), math.Inf(-1), 0.0
	for _, e := range r.Estimates {
		v := e.FairValue.Float64()
		lo, hi, sum = math.Min(lo, v), math.Max(hi, v), sum+v
	}
	if r.Low.Float64() != lo {
		t.Errorf("Low = %v, want %v", r.Low.Float64(), lo)
	}
	if r.High.Float64() != hi {
		t.Errorf("High = %v, want %v", r.High.Float64(), hi)
	}
	if want := sum / float64(len(r.Estimates)); math.Abs(r.Mid.Float64()-want) > 0.01 {
		t.Errorf("Mid = %v, want %v", r.Mid.Float64(), want)
	}
}

func TestAssessSkipsInapplicableModels(t *testing.T) {
	tests := []struct {
		name       string
		f          Fundamentals
		wantModels []Model
	}{
		{
			name: "negative earnings keeps only dcf",
			f: Fundamentals{
				EPS:                  money(-2),
				BookValuePerShare:    money(10),
				FreeCashFlowPerShare: money(3),
			},
			wantModels: []Model{ModelDCF},
		},
		{
			name: "no book value drops graham",
			f: Fundamentals{
				EPS:                  money(5),
				FreeCashFlowPerShare: money(3),
			},
			wantModels: []Model{ModelPEMultiple, ModelDCF},
		},
		{
			name: "no cash flow drops dcf",
			f: Fundamentals{
				EPS:               money(5),
				BookValuePerShare: money(10),
			},
			wantModels: []Model{ModelGraham, ModelPEMultiple},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Assess(tc.f)
			if err != nil {
				t.Fatalf("Assess: %v", err)
			}
			if len(r.Estimates) != len(tc.wantModels) {
				t.Fatalf("estimates = %v, want models %v", r.Estimates, tc.wantModels)
			}
			for i, m := range tc.wantModels {
				if r.Estimates[i].Model != m {
					t.Errorf("estimate[%d] = %q, want %q", i, r.Estimates[i].Model, m)
				}
			}
		})
	}
}

func TestAssessInsufficientData(t *testing.T) {
	_, err := Assess(Fundamentals{EPS: money(-1)})
	if !errors.Is(err, ErrInsufficientData) {
		t.Errorf("err = %v, want ErrInsufficientData", err)
	}
}

func TestAssessClampsGrowth(t *testing.T) {
	f := Fundamentals{EPS: money(2), EPSGrowth5Y: 80} // way past the cap
	r, err := Assess(f)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}
	// Multiple must be clamped to MaxFairPE: 2 × 35 = 70, not 2 × (8.5+160).
	if got := estimate(t, r, ModelPEMultiple); math.Abs(got-2*MaxFairPE) > 0.01 {
		t.Errorf("pe_multiple = %v, want %v (clamped)", got, 2*MaxFairPE)
	}
}

func TestAssessNegativeGrowthDegradesToBaseMultiple(t *testing.T) {
	f := Fundamentals{EPS: money(2), EPSGrowth5Y: -30}
	r, err := Assess(f)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}
	if got := estimate(t, r, ModelPEMultiple); math.Abs(got-2*BaseFairPE) > 0.01 {
		t.Errorf("pe_multiple = %v, want %v (no-growth multiple)", got, 2*BaseFairPE)
	}
}

func TestVerdict(t *testing.T) {
	r := Result{Mid: money(100)}

	tests := []struct {
		name string
		last float64
		want Verdict
	}{
		{"well below fair value", 80, VerdictUndervalued},
		{"just inside the band low", 90, VerdictFairlyValued},
		{"at fair value", 100, VerdictFairlyValued},
		{"just inside the band high", 110, VerdictFairlyValued},
		{"well above fair value", 130, VerdictOvervalued},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.Verdict(money(tc.last)); got != tc.want {
				t.Errorf("Verdict(%v) = %q, want %q", tc.last, got, tc.want)
			}
		})
	}
}

func TestVerdictZeroPrice(t *testing.T) {
	r := Result{Mid: money(100)}
	if got := r.Verdict(marketdata.Money{}); got != VerdictFairlyValued {
		t.Errorf("Verdict(0) = %q, want fairly_valued", got)
	}
}
