package currency

import (
	"errors"
	"strings"
)

type Code string

const (
	SEK Code = "SEK"
	DKK Code = "DKK"
	EUR Code = "EUR"
	CHF Code = "CHF"
)

var ErrUnsupportedCurrency = errors.New("unsupported currency code")

func Parse(raw string) (Code, error) {
	normalized := Code(strings.ToUpper(strings.TrimSpace(raw)))
	switch normalized {
	case SEK, DKK, EUR, CHF:
		return normalized, nil
	default:
		return "", ErrUnsupportedCurrency
	}
}

func (c Code) IsSupported() bool {
	_, err := Parse(string(c))
	return err == nil
}
