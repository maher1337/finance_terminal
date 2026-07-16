package marketdata

import "testing"

func TestNewInstrument(t *testing.T) {
	tk, err := NewTicker("aapl")
	if err != nil {
		t.Fatalf("NewTicker: %v", err)
	}

	inst := NewInstrument(tk, "  Apple Inc. Common Stock  ", "  NASDAQ ")

	if got := inst.Ticker().String(); got != "AAPL" {
		t.Errorf("Ticker() = %q, want AAPL", got)
	}
	if got := inst.Name(); got != "Apple Inc. Common Stock" {
		t.Errorf("Name() = %q, want trimmed name", got)
	}
	if got := inst.Exchange(); got != "NASDAQ" {
		t.Errorf("Exchange() = %q, want NASDAQ", got)
	}
	if inst.IsZero() {
		t.Error("IsZero() = true, want false for a populated instrument")
	}
}

func TestInstrumentZeroValue(t *testing.T) {
	var inst Instrument
	if !inst.IsZero() {
		t.Error("IsZero() = false, want true for the zero value")
	}
}
