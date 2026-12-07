package money

import (
	"errors"
	"math"
	"testing"
)

func TestNewAcceptsSupportedCurrencies(t *testing.T) {
	for _, currency := range []Currency{SEK, DKK, NOK, EUR} {
		got, err := New(1234, currency)
		if err != nil {
			t.Fatalf("New(%q) returned error: %v", currency, err)
		}
		if got.Amount() != 1234 || got.Currency() != currency {
			t.Fatalf("New(%q) = (%d, %q), want (1234, %q)", currency, got.Amount(), got.Currency(), currency)
		}
	}
}

func TestNewRejectsUnsupportedCurrency(t *testing.T) {
	if _, err := New(100, Currency("USD")); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Fatalf("New(USD) error = %v, want ErrUnsupportedCurrency", err)
	}
}

func TestAddAndSub(t *testing.T) {
	left, _ := New(1250, EUR)
	right, _ := New(250, EUR)

	sum, err := left.Add(right)
	if err != nil || sum.Amount() != 1500 || sum.Currency() != EUR {
		t.Fatalf("Add() = (%d, %q, %v), want (1500, EUR, nil)", sum.Amount(), sum.Currency(), err)
	}

	difference, err := left.Sub(right)
	if err != nil || difference.Amount() != 1000 || difference.Currency() != EUR {
		t.Fatalf("Sub() = (%d, %q, %v), want (1000, EUR, nil)", difference.Amount(), difference.Currency(), err)
	}
}

func TestArithmeticRejectsCurrencyMismatch(t *testing.T) {
	sek, _ := New(100, SEK)
	dkk, _ := New(100, DKK)

	if _, err := sek.Add(dkk); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Add() error = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := sek.Sub(dkk); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Sub() error = %v, want ErrCurrencyMismatch", err)
	}
}

func TestAddDetectsOverflow(t *testing.T) {
	max, _ := New(math.MaxInt64, SEK)
	one, _ := New(1, SEK)
	if _, err := max.Add(one); !errors.Is(err, ErrOverflow) {
		t.Fatalf("Add() error = %v, want ErrOverflow", err)
	}
}

func TestSubDetectsOverflow(t *testing.T) {
	min, _ := New(math.MinInt64, SEK)
	one, _ := New(1, SEK)
	if _, err := min.Sub(one); !errors.Is(err, ErrOverflow) {
		t.Fatalf("Sub() error = %v, want ErrOverflow", err)
	}
}
