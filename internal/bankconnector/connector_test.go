package bankconnector_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/bankconnector"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

func TestSubmit_NordicAndSwissRails(t *testing.T) {
	cases := []struct {
		country  string
		curr     currency.Code
		wantRail bankconnector.Rail
	}{
		{country: "SE", curr: currency.SEK, wantRail: bankconnector.RailRIK2SEK},
		{country: "dk", curr: currency.DKK, wantRail: bankconnector.RailSumclearDKK},
		{country: " FI ", curr: currency.EUR, wantRail: bankconnector.RailSEPAEUR},
		{country: "CH", curr: currency.CHF, wantRail: bankconnector.RailSICCHF},
	}

	for _, tc := range cases {
		rec, err := bankconnector.Submit(bankconnector.TransferRequest{
			Reference:   "pay-ref-001",
			Country:     tc.country,
			Currency:    tc.curr,
			AmountMinor: 15000,
		})
		if err != nil {
			t.Fatalf("expected submit success for %s/%s, got %v", tc.country, tc.curr, err)
		}
		if rec.Rail != tc.wantRail || rec.Status != "ACCEPTED" || rec.Reference != "pay-ref-001" {
			t.Fatalf("unexpected receipt for %s/%s: %+v", tc.country, tc.curr, rec)
		}
	}
}

func TestSubmit_ValidationErrors(t *testing.T) {
	if _, err := bankconnector.Submit(bankconnector.TransferRequest{
		Reference:   "   ",
		Country:     "SE",
		Currency:    currency.SEK,
		AmountMinor: 1000,
	}); !errors.Is(err, bankconnector.ErrMissingReference) {
		t.Fatalf("expected ErrMissingReference, got %v", err)
	}

	if _, err := bankconnector.Submit(bankconnector.TransferRequest{
		Reference:   "ref-2",
		Country:     "SE",
		Currency:    currency.SEK,
		AmountMinor: 0,
	}); !errors.Is(err, bankconnector.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}

	if _, err := bankconnector.Submit(bankconnector.TransferRequest{
		Reference:   "ref-3",
		Country:     "US",
		Currency:    currency.EUR,
		AmountMinor: 1000,
	}); !errors.Is(err, bankconnector.ErrUnsupportedCountry) {
		t.Fatalf("expected ErrUnsupportedCountry, got %v", err)
	}

	if _, err := bankconnector.Submit(bankconnector.TransferRequest{
		Reference:   "ref-4",
		Country:     "SE",
		Currency:    currency.EUR,
		AmountMinor: 1000,
	}); !errors.Is(err, bankconnector.ErrCurrencyRailMismatch) {
		t.Fatalf("expected ErrCurrencyRailMismatch, got %v", err)
	}
}
