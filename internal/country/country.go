package country

import (
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

type Code string

const (
	SE Code = "SE"
	DK Code = "DK"
	FI Code = "FI"
	CH Code = "CH"
)

type Info struct {
	Code            Code
	DefaultCurrency currency.Code
}

var ErrUnsupportedCountry = errors.New("unsupported country code")

func Lookup(raw string) (Info, error) {
	normalized := Code(strings.ToUpper(strings.TrimSpace(raw)))
	switch normalized {
	case SE:
		return Info{Code: SE, DefaultCurrency: currency.SEK}, nil
	case DK:
		return Info{Code: DK, DefaultCurrency: currency.DKK}, nil
	case FI:
		return Info{Code: FI, DefaultCurrency: currency.EUR}, nil
	case CH:
		return Info{Code: CH, DefaultCurrency: currency.CHF}, nil
	default:
		return Info{}, ErrUnsupportedCountry
	}
}
