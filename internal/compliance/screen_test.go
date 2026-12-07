package compliance_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/compliance"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

func TestScreen_ApprovedAndRejected(t *testing.T) {
	okRes, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "cust-se-001",
		Country:    "se",
		Currency:   currency.SEK,
		Verified:   true,
		Sanctioned: false,
	})
	if err != nil {
		t.Fatalf("expected compliant check success, got %v", err)
	}
	if okRes.Status != compliance.Approved || okRes.Reason != "compliant" {
		t.Fatalf("expected APPROVED/compliant, got %+v", okRes)
	}

	sanctionedRes, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "cust-ch-002",
		Country:    "CH",
		Currency:   currency.CHF,
		Verified:   true,
		Sanctioned: true,
	})
	if err != nil {
		t.Fatalf("expected sanctioned screen to return result without error, got %v", err)
	}
	if sanctionedRes.Status != compliance.Rejected || sanctionedRes.Reason != "sanctions_match" {
		t.Fatalf("expected REJECTED/sanctions_match, got %+v", sanctionedRes)
	}

	unverifiedRes, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "cust-dk-003",
		Country:    "DK",
		Currency:   currency.DKK,
		Verified:   false,
		Sanctioned: false,
	})
	if err != nil {
		t.Fatalf("expected unverified screen to return result without error, got %v", err)
	}
	if unverifiedRes.Status != compliance.Rejected || unverifiedRes.Reason != "kyc_unverified" {
		t.Fatalf("expected REJECTED/kyc_unverified, got %+v", unverifiedRes)
	}

	badCountryRes, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "cust-fi-004",
		Country:    "US",
		Currency:   currency.EUR,
		Verified:   true,
		Sanctioned: false,
	})
	if err != nil {
		t.Fatalf("expected unsupported jurisdiction screen to return result without error, got %v", err)
	}
	if badCountryRes.Status != compliance.Rejected || badCountryRes.Reason != "unsupported_jurisdiction" {
		t.Fatalf("expected REJECTED/unsupported_jurisdiction, got %+v", badCountryRes)
	}
}

func TestScreen_ValidationErrors(t *testing.T) {
	if _, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "   ",
		Country:    "FI",
		Currency:   currency.EUR,
		Verified:   true,
	}); !errors.Is(err, compliance.ErrMissingCustomerID) {
		t.Fatalf("expected ErrMissingCustomerID, got %v", err)
	}

	if _, err := compliance.Screen(compliance.CheckRequest{
		CustomerID: "cust-005",
		Country:    "SE",
		Currency:   currency.Code("USD"),
		Verified:   true,
	}); !errors.Is(err, compliance.ErrUnsupportedCurrency) {
		t.Fatalf("expected ErrUnsupportedCurrency, got %v", err)
	}
}
