package marketdata

import (
	"testing"
	"time"
)

func TestBarIntervalValid(t *testing.T) {
	tests := []struct {
		in   BarInterval
		want bool
	}{
		{Interval5Min, true},
		{Interval30Min, true},
		{Interval1Hour, true},
		{Interval1Day, true},
		{Interval1Week, true},
		{BarInterval("1min"), false},
		{BarInterval(""), false},
		{BarInterval("garbage"), false},
	}
	for _, tt := range tests {
		if got := tt.in.Valid(); got != tt.want {
			t.Errorf("BarInterval(%q).Valid() = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestNewBar(t *testing.T) {
	at := time.Date(2026, 7, 1, 14, 30, 0, 0, time.UTC)
	b := NewBar(
		at,
		NewMoneyFromFloat(100.10),
		NewMoneyFromFloat(101.50),
		NewMoneyFromFloat(99.75),
		NewMoneyFromFloat(101.00),
		250_000,
	)

	if !b.Time.Equal(at) {
		t.Errorf("Time = %v, want %v", b.Time, at)
	}
	if b.Open.String() != "100.10" || b.High.String() != "101.50" ||
		b.Low.String() != "99.75" || b.Close.String() != "101.00" {
		t.Errorf("OHLC = %s/%s/%s/%s", b.Open, b.High, b.Low, b.Close)
	}
	if b.Volume != 250_000 {
		t.Errorf("Volume = %d, want 250000", b.Volume)
	}
}
