// Package fx provides currency conversion using integer minor units.
package fx

import (
	"errors"
	"math"
	"math/big"
	"sync"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

var (
	ErrUnsupportedPair = errors.New("unsupported currency conversion pair")
	ErrInvalidRate     = errors.New("exchange rate must be finite and positive")
	ErrNegativeAmount  = errors.New("amount must be non-negative")
	ErrOverflow        = errors.New("converted amount overflows int64")
)

// Converter stores exchange rates as exact rational representations of the
// float64 values supplied to SetRate. For decimal-exact rates, a future API
// should accept decimal strings or numerator/denominator values directly.
type Converter struct {
	mu    sync.RWMutex
	rates map[currency.Code]map[currency.Code]*big.Rat
}

// NewConverter creates a converter with identity rates for supported currencies.
func NewConverter() *Converter {
	c := &Converter{
		rates: make(map[currency.Code]map[currency.Code]*big.Rat),
	}
	for _, code := range []currency.Code{currency.SEK, currency.DKK, currency.EUR, currency.CHF} {
		_ = c.SetRate(code, code, 1)
	}
	return c
}

// SetRate sets the number of target-currency minor units per source-currency
// minor unit. Rates must be finite and greater than zero.
func (c *Converter) SetRate(from, to currency.Code, rate float64) error {
	if !from.IsSupported() || !to.IsSupported() {
		return ErrUnsupportedPair
	}
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return ErrInvalidRate
	}

	rational := new(big.Rat).SetFloat64(rate)
	if rational == nil || rational.Sign() <= 0 {
		return ErrInvalidRate
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.rates == nil {
		c.rates = make(map[currency.Code]map[currency.Code]*big.Rat)
	}
	if c.rates[from] == nil {
		c.rates[from] = make(map[currency.Code]*big.Rat)
	}
	c.rates[from][to] = rational
	return nil
}

// ConvertMinor converts a non-negative amount expressed in minor units.
// Results are rounded to the nearest minor unit, with exact half values
// rounded upward. An overflow is reported instead of wrapping or saturating.
func (c *Converter) ConvertMinor(from, to currency.Code, amountMinor int64) (int64, error) {
	if amountMinor < 0 {
		return 0, ErrNegativeAmount
	}
	if !from.IsSupported() || !to.IsSupported() {
		return 0, ErrUnsupportedPair
	}
	if from == to {
		return amountMinor, nil
	}

	c.mu.RLock()
	rate, ok := c.rates[from][to]
	if ok {
		rate = new(big.Rat).Set(rate)
	}
	c.mu.RUnlock()

	if !ok || rate == nil || rate.Sign() <= 0 {
		return 0, ErrUnsupportedPair
	}

	amount := new(big.Rat).Mul(new(big.Rat).SetInt64(amountMinor), rate)
	numerator := new(big.Int).Set(amount.Num())
	denominator := amount.Denom()

	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if new(big.Int).Lsh(remainder, 1).Cmp(denominator) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() {
		return 0, ErrOverflow
	}
	return quotient.Int64(), nil
}
