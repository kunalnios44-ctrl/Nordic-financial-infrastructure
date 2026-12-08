package bankconnector

import (
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/country"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

type Rail string

const (
	RailRIK2SEK     Rail = "RIK2_SEK"
	RailSumclearDKK Rail = "SUMCLEAR_DKK"
	RailSEPAEUR     Rail = "SEPA_EUR"
	RailSICCHF      Rail = "SIC_CHF"
)

type TransferRequest struct {
	Reference   string
	Country     string
	Currency    currency.Code
	AmountMinor int64
}

type Receipt struct {
	Reference string
	Rail      Rail
	Status    string
}

var (
	ErrMissingReference     = errors.New("transfer reference is required")
	ErrInvalidAmount        = errors.New("transfer amount must be positive")
	ErrUnsupportedCountry   = errors.New("unsupported destination country")
	ErrCurrencyRailMismatch = errors.New("currency does not match country clearing rail")
)

func Submit(req TransferRequest) (Receipt, error) {
	ref := strings.TrimSpace(req.Reference)
	if ref == "" {
		return Receipt{}, ErrMissingReference
	}
	if req.AmountMinor <= 0 {
		return Receipt{}, ErrInvalidAmount
	}

	info, err := country.Lookup(req.Country)
	if err != nil {
		return Receipt{}, ErrUnsupportedCountry
	}
	if info.DefaultCurrency != req.Currency {
		return Receipt{}, ErrCurrencyRailMismatch
	}

	var rail Rail
	switch info.Code {
	case country.SE:
		rail = RailRIK2SEK
	case country.DK:
		rail = RailSumclearDKK
	case country.FI:
		rail = RailSEPAEUR
	case country.CH:
		rail = RailSICCHF
	default:
		return Receipt{}, ErrUnsupportedCountry
	}

	return Receipt{
		Reference: ref,
		Rail:      rail,
		Status:    "ACCEPTED",
	}, nil
}
