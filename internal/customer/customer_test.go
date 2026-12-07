package customer_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/customer"
)

func TestCustomer_Lifecycle(t *testing.T) {
	cust, err := customer.New("cust-01", "Aino Lindholm", "aino.lindholm@example.fi", "fi")
	if err != nil {
		t.Fatalf("unexpected error creating customer: %v", err)
	}
	if cust.Status != customer.StatusPending {
		t.Fatalf("expected StatusPending, got %q", cust.Status)
	}
	if cust.Country != "FI" {
		t.Fatalf("expected country FI, got %q", cust.Country)
	}

	if err := cust.Verify(); err != nil {
		t.Fatalf("unexpected verify error: %v", err)
	}
	if cust.Status != customer.StatusVerified {
		t.Fatalf("expected StatusVerified, got %q", cust.Status)
	}

	cust.Suspend()
	if cust.Status != customer.StatusSuspended {
		t.Fatalf("expected StatusSuspended, got %q", cust.Status)
	}

	err = cust.Verify()
	if !errors.Is(err, customer.ErrCustomerLocked) {
		t.Fatalf("expected ErrCustomerLocked after suspension, got %v", err)
	}
}

func TestCustomer_ValidationErrors(t *testing.T) {
	if _, err := customer.New("", "Test User", "test@example.se", "SE"); !errors.Is(err, customer.ErrEmptyCustomerID) {
		t.Fatalf("expected ErrEmptyCustomerID, got %v", err)
	}
	if _, err := customer.New("c-2", "", "test@example.se", "SE"); !errors.Is(err, customer.ErrEmptyFullName) {
		t.Fatalf("expected ErrEmptyFullName, got %v", err)
	}
	if _, err := customer.New("c-3", "Test User", "invalid-email", "SE"); !errors.Is(err, customer.ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}
