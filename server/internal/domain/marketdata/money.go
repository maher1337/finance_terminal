package marketdata

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// moneyScale is the fixed-point scale: amounts are stored as integer
// ten-thousandths (4 decimal places), enough precision for US equity prices
// while avoiding floating-point drift in storage and comparison.
const moneyScale = 10000

// Money is a value object representing a monetary amount in USD (equities only at
// launch). It is stored as a scaled integer and is immutable.
type Money struct {
	e4 int64 // amount * 10000
}

// ErrInvalidMoney is returned when a string cannot be parsed as money.
var ErrInvalidMoney = errors.New("marketdata: invalid money value")

// NewMoneyFromFloat builds Money from a float (e.g. a JSON price from a vendor),
// rounding to the nearest ten-thousandth.
func NewMoneyFromFloat(f float64) Money {
	return Money{e4: int64(math.Round(f * moneyScale))}
}

// ParseMoney parses a decimal string such as "123.45" into Money.
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Money{}, ErrInvalidMoney
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Money{}, fmt.Errorf("%w: %q", ErrInvalidMoney, s)
	}
	return NewMoneyFromFloat(f), nil
}

// Float64 returns the amount as a float for serialization to the UI.
func (m Money) Float64() float64 { return float64(m.e4) / moneyScale }

// E4 returns the raw scaled integer (amount × 10000). Use it to persist money
// exactly, without a float round-trip.
func (m Money) E4() int64 { return m.e4 }

// MoneyFromE4 rebuilds Money from a scaled integer (amount × 10000), the inverse
// of E4 — used when reading persisted amounts back.
func MoneyFromE4(e4 int64) Money { return Money{e4: e4} }

// Sub returns m - other.
func (m Money) Sub(other Money) Money { return Money{e4: m.e4 - other.e4} }

// IsZero reports whether the amount is exactly zero.
func (m Money) IsZero() bool { return m.e4 == 0 }

// String formats the amount with two decimal places (display default).
func (m Money) String() string { return strconv.FormatFloat(m.Float64(), 'f', 2, 64) }
