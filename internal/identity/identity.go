package identity

import (
	"errors"
	"strings"
	"time"
)

type Provider string

const (
	BankIDSE  Provider = "BANKID_SE"
	MitIDDK   Provider = "MITID_DK"
	FTNFI     Provider = "FTN_FI"
	SwissIDCH Provider = "SWISSID_CH"
)

type Assertion struct {
	SubjectID string
	Provider  Provider
	IssuedAt  time.Time
	ExpiresAt time.Time
}

var (
	ErrMissingSubject       = errors.New("identity subject id is required")
	ErrUnsupportedProvider  = errors.New("unsupported nordic/swiss identity provider")
	ErrInvalidValidity      = errors.New("identity assertion validity window is invalid")
	ErrAssertionExpired     = errors.New("identity assertion has expired")
	ErrAssertionNotYetValid = errors.New("identity assertion is not valid yet")
)

func ParseProvider(raw string) (Provider, error) {
	switch Provider(strings.ToUpper(strings.TrimSpace(raw))) {
	case BankIDSE:
		return BankIDSE, nil
	case MitIDDK:
		return MitIDDK, nil
	case FTNFI:
		return FTNFI, nil
	case SwissIDCH:
		return SwissIDCH, nil
	default:
		return "", ErrUnsupportedProvider
	}
}

func Verify(a Assertion, now time.Time) error {
	if strings.TrimSpace(a.SubjectID) == "" {
		return ErrMissingSubject
	}
	if _, err := ParseProvider(string(a.Provider)); err != nil {
		return err
	}
	if a.IssuedAt.IsZero() || a.ExpiresAt.IsZero() || !a.ExpiresAt.After(a.IssuedAt) {
		return ErrInvalidValidity
	}
	if now.Before(a.IssuedAt) {
		return ErrAssertionNotYetValid
	}
	if !now.Before(a.ExpiresAt) {
		return ErrAssertionExpired
	}
	return nil
}
