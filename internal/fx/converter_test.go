package fx_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/fx"
)

func TestConverter_ConvertMinor(t *testing.T) {
	conv := fx.NewConverter()

	same, err := conv.ConvertMinor(currency.SEK, currency.SEK, 12500)
	if err != nil {
		t.Fatalf("expected same-currency conversion success, got %v", err)
	}
	if same != 12500 {
		t.Fatalf("expected 12500, got %d", same)
	}

	if err := conv.SetRate(currency.EUR, currency.SEK, 11.25); err != nil {
		t.Fatalf("expected SetRate success, got %v", err)
	}

	converted, err := conv.ConvertMinor(currency.EUR, currency.SEK, 1000)
	if err != nil {
		t.Fatalf("expected conversion success, got %v", err)
	}
	if converted != 11250 {
		t.Fatalf("expected 11250, got %d", converted)
	}
}

func TestConverter_Errors(t *testing.T) {
	conv := fx.NewConverter()

	if err := conv.SetRate(currency.Code("USD"), currency.SEK, 10.5); !errors.Is(err, fx.ErrUnsupportedPair) {
		t.Fatalf("expected ErrUnsupportedPair for unsupported currency, got %v", err)
	}

	if err := conv.SetRate(currency.SEK, currency.EUR, 0); !errors.Is(err, fx.ErrInvalidRate) {
		t.Fatalf("expected ErrInvalidRate for zero rate, got %v", err)
	}

	if _, err := conv.ConvertMinor(currency.SEK, currency.EUR, -50); !errors.Is(err, fx.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount for negative amount, got %v", err)
	}

	if _, err := conv.ConvertMinor(currency.DKK, currency.CHF, 1000); !errors.Is(err, fx.ErrUnsupportedPair) {
		t.Fatalf("expected ErrUnsupportedPair when rate is missing, got %v", err)
	}
}
