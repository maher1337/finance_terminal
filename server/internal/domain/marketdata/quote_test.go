package marketdata

import (
	"math"
	"testing"
	"time"
)

func TestNewQuote(t *testing.T) {
	tkr, _ := NewTicker("AAPL")
	at := time.Date(2026, 6, 30, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		last          float64
		prevClose     float64
		wantChange    string
		wantPercent   float64
	}{
		{name: "gain", last: 150, prevClose: 148, wantChange: "2.00", wantPercent: 1.3513513},
		{name: "loss", last: 95.5, prevClose: 100, wantChange: "-4.50", wantPercent: -4.5},
		{name: "flat", last: 100, prevClose: 100, wantChange: "0.00", wantPercent: 0},
		{name: "no prev close avoids div by zero", last: 50, prevClose: 0, wantChange: "50.00", wantPercent: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := NewQuote(tkr, NewMoneyFromFloat(tc.last), NewMoneyFromFloat(tc.prevClose), 1000, at)

			if got := q.Change.String(); got != tc.wantChange {
				t.Errorf("Change = %q, want %q", got, tc.wantChange)
			}
			if math.Abs(q.ChangePercent-tc.wantPercent) > 1e-4 {
				t.Errorf("ChangePercent = %v, want ~%v", q.ChangePercent, tc.wantPercent)
			}
			if q.Ticker != tkr {
				t.Errorf("Ticker = %v, want %v", q.Ticker, tkr)
			}
			if q.Volume != 1000 {
				t.Errorf("Volume = %d, want 1000", q.Volume)
			}
		})
	}
}
