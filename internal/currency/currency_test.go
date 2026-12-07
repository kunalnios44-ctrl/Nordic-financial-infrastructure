package currency_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

func TestCurrency_ParseAndIsSupported(t *testing.T) {
	cases := []struct {
		input string
		want  currency.Code
	}{
		{input: "sek", want: currency.SEK},
		{input: " DKK ", want: currency.DKK},
		{input: "eur", want: currency.EUR},
		{input: " chf\n", want: currency.CHF},
	}

	for _, tc := range cases {
		got, err := currency.Parse(tc.input)
		if err != nil {
			t.Fatalf("expected parse success for %q, got %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("expected %q for %q, got %q", tc.want, tc.input, got)
		}
		if !got.IsSupported() {
			t.Fatalf("expected %q to be supported", got)
		}
	}
}

func TestCurrency_Unsupported(t *testing.T) {
	for _, bad := range []string{"", "   ", "USD", "INR", "JPY"} {
		_, err := currency.Parse(bad)
		if !errors.Is(err, currency.ErrUnsupportedCurrency) {
			t.Fatalf("expected ErrUnsupportedCurrency for %q, got %v", bad, err)
		}
		if currency.Code(bad).IsSupported() {
			t.Fatalf("expected %q not to be supported", bad)
		}
	}
}
