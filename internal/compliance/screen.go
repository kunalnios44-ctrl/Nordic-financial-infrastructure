package compliance

import (
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/country"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

type Status string

const (
	Approved Status = "APPROVED"
	Rejected Status = "REJECTED"
)

type CheckRequest struct {
	CustomerID string
	Country    string
	Currency   currency.Code
	Verified   bool
	Sanctioned bool
}

type Result struct {
	Status Status
	Reason string
}

var (
	ErrMissingCustomerID   = errors.New("customer id is required")
	ErrUnsupportedCurrency = errors.New("unsupported currency for compliance check")
)

// Screen evaluates a customer's basic compliance eligibility.
// Validation errors are returned separately from policy rejections.
func Screen(req CheckRequest) (Result, error) {
	if strings.TrimSpace(req.CustomerID) == "" {
		return Result{}, ErrMissingCustomerID
	}
	if !req.Currency.IsSupported() {
		return Result{}, ErrUnsupportedCurrency
	}
	if req.Sanctioned {
		return Result{Status: Rejected, Reason: "sanctions_match"}, nil
	}
	if !req.Verified {
		return Result{Status: Rejected, Reason: "kyc_unverified"}, nil
	}
	if _, err := country.Lookup(req.Country); err != nil {
		return Result{Status: Rejected, Reason: "unsupported_jurisdiction"}, nil
	}
	return Result{Status: Approved, Reason: "compliant"}, nil
}
