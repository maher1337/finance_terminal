package marketdata

import (
	"errors"
	"math"
	"testing"
)

func TestNewMoneyFromFloat(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{123.45, "123.45"},
		{0, "0.00"},
		{99.999, "100.00"},   // rounds at 2dp display
		{0.0001, "0.00"},     // smallest representable unit
		{-5.5, "-5.50"},      // negatives (e.g. change)
		{1234.5678, "1234.57"},
	}
	for _, tc := range tests {
		if got := NewMoneyFromFloat(tc.in).String(); got != tc.want {
			t.Errorf("NewMoneyFromFloat(%v).String() = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseMoney(t *testing.T) {
	tests := []struct {
		in      string
		want    float64
		wantErr bool
	}{
		{"123.45", 123.45, false},
		{"  10  ", 10, false},
		{"", 0, true},
		{"abc", 0, true},
	}
	for _, tc := range tests {
		got, err := ParseMoney(tc.in)
		if tc.wantErr {
			if !errors.Is(err, ErrInvalidMoney) {
				t.Errorf("ParseMoney(%q) err = %v, want ErrInvalidMoney", tc.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseMoney(%q) unexpected err: %v", tc.in, err)
			continue
		}
		if math.Abs(got.Float64()-tc.want) > 1e-9 {
			t.Errorf("ParseMoney(%q) = %v, want %v", tc.in, got.Float64(), tc.want)
		}
	}
}

func TestMoneySub(t *testing.T) {
	a := NewMoneyFromFloat(150.25)
	b := NewMoneyFromFloat(148.00)
	if got := a.Sub(b).String(); got != "2.25" {
		t.Errorf("Sub = %q, want %q", got, "2.25")
	}
	if !NewMoneyFromFloat(0).IsZero() {
		t.Error("0 should be zero")
	}
	if NewMoneyFromFloat(0.01).IsZero() {
		t.Error("0.01 should not be zero")
	}
}
