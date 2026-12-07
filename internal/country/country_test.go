package country_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/country"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

func TestCountry_LookupSupported(t *testing.T) {
	cases := []struct {
		input string
		code  country.Code
		curr  currency.Code
	}{
		{input: "se", code: country.SE, curr: currency.SEK},
		{input: " DK ", code: country.DK, curr: currency.DKK},
		{input: "fi", code: country.FI, curr: currency.EUR},
		{input: " ch\n", code: country.CH, curr: currency.CHF},
	}

	for _, tc := range cases {
		info, err := country.Lookup(tc.input)
		if err != nil {
			t.Fatalf("expected lookup success for %q, got %v", tc.input, err)
		}
		if info.Code != tc.code || info.DefaultCurrency != tc.curr {
			t.Fatalf("unexpected info for %q: got %+v, want code=%q curr=%q", tc.input, info, tc.code, tc.curr)
		}
	}
}

func TestCountry_Unsupported(t *testing.T) {
	for _, bad := range []string{"", "   ", "US", "IN", "NO"} {
		_, err := country.Lookup(bad)
		if !errors.Is(err, country.ErrUnsupportedCountry) {
			t.Fatalf("expected ErrUnsupportedCountry for %q, got %v", bad, err)
		}
	}
}
