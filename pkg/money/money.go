// Package money provides exact, integer-minor-unit monetary values.
package money

import "errors"

// Currency identifies a supported ISO 4217 currency.
type Currency string

const (
	SEK Currency = "SEK"
	DKK Currency = "DKK"
	NOK Currency = "NOK"
	EUR Currency = "EUR"
)

var (
	// ErrUnsupportedCurrency indicates that a currency is not supported.
	ErrUnsupportedCurrency = errors.New("unsupported currency")
	// ErrCurrencyMismatch indicates that an operation used different currencies.
	ErrCurrencyMismatch = errors.New("currency mismatch")
	// ErrOverflow indicates that an arithmetic operation exceeds int64 range.
	ErrOverflow = errors.New("money amount overflow")
)

const (
	maxInt64 = int64(1<<63 - 1)
	minInt64 = -1 << 63
)

// Money stores an amount in the currency's minor unit (for example, cents).
// Its fields are private so values can only be created through New.
type Money struct {
	amount   int64
	currency Currency
}

// New constructs a Money value after validating its currency.
// The amount is expressed in minor units, not a floating-point major unit.
func New(amount int64, currency Currency) (Money, error) {
	switch currency {
	case SEK, DKK, NOK, EUR:
		return Money{amount: amount, currency: currency}, nil
	default:
		return Money{}, ErrUnsupportedCurrency
	}
}

// Amount returns the signed amount in minor units.
func (m Money) Amount() int64 {
	return m.amount
}

// Currency returns the ISO 4217 currency code.
func (m Money) Currency() Currency {
	return m.currency
}

// Add returns the sum of two values with the same currency.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if (other.amount > 0 && m.amount > maxInt64-other.amount) ||
		(other.amount < 0 && m.amount < minInt64-other.amount) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

// Sub returns the difference of two values with the same currency.
func (m Money) Sub(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if (other.amount < 0 && m.amount > maxInt64+other.amount) ||
		(other.amount > 0 && m.amount < minInt64+other.amount) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount - other.amount, currency: m.currency}, nil
}
