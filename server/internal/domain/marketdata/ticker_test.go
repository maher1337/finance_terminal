package marketdata

import (
	"errors"
	"testing"
)

func TestNewTicker(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "simple", raw: "AAPL", want: "AAPL"},
		{name: "lowercases are normalized", raw: "msft", want: "MSFT"},
		{name: "trims whitespace", raw: "  TSLA  ", want: "TSLA"},
		{name: "dotted class", raw: "BRK.B", want: "BRK.B"},
		{name: "hyphenated class", raw: "RDS-A", want: "RDS-A"},
		{name: "empty", raw: "", wantErr: ErrEmptyTicker},
		{name: "only whitespace", raw: "   ", wantErr: ErrEmptyTicker},
		{name: "leading digit", raw: "1AA", wantErr: ErrInvalidTicker},
		{name: "illegal char", raw: "AA$", wantErr: ErrInvalidTicker},
		{name: "too long", raw: "ABCDEFGHIJK", wantErr: ErrInvalidTicker},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewTicker(tc.raw)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("NewTicker(%q) error = %v, want %v", tc.raw, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewTicker(%q) unexpected error: %v", tc.raw, err)
			}
			if got.String() != tc.want {
				t.Errorf("NewTicker(%q) = %q, want %q", tc.raw, got.String(), tc.want)
			}
			if got.IsZero() {
				t.Errorf("NewTicker(%q) returned a zero Ticker", tc.raw)
			}
		})
	}
}

func TestTickerZeroValue(t *testing.T) {
	var zero Ticker
	if !zero.IsZero() {
		t.Error("zero-value Ticker.IsZero() = false, want true")
	}
	if zero.String() != "" {
		t.Errorf("zero-value Ticker.String() = %q, want empty", zero.String())
	}
}
