package settlement_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/settlement"
)

func TestSettlement_SettleAndFinalization(t *testing.T) {
	created := time.Date(2026, 12, 7, 16, 49, 0, 0, time.UTC)
	settledAt := time.Date(2026, 12, 7, 16, 50, 0, 0, time.UTC)

	s, err := settlement.New("stl-se-01", "pay-se-01", 32000, "SEK", created)
	if err != nil {
		t.Fatalf("unexpected error creating settlement: %v", err)
	}
	if s.Status != settlement.StatusPending {
		t.Fatalf("expected StatusPending, got %q", s.Status)
	}

	if err := s.MarkSettled(settledAt); err != nil {
		t.Fatalf("unexpected settle error: %v", err)
	}
	if s.Status != settlement.StatusSettled || s.SettledAt == nil || !s.SettledAt.Equal(settledAt) {
		t.Fatalf("unexpected settled state: %+v", s)
	}

	err = s.Cancel()
	if !errors.Is(err, settlement.ErrAlreadyFinalized) {
		t.Fatalf("expected ErrAlreadyFinalized when cancelling settled settlement, got %v", err)
	}
}

func TestSettlement_CancelAndValidationErrors(t *testing.T) {
	created := time.Date(2026, 12, 7, 16, 49, 0, 0, time.UTC)

	s, err := settlement.New("stl-dk-02", "pay-dk-02", 12000, "DKK", created)
	if err != nil {
		t.Fatalf("unexpected error creating settlement: %v", err)
	}
	if err := s.Cancel(); err != nil {
		t.Fatalf("unexpected cancel error: %v", err)
	}
	if s.Status != settlement.StatusCancelled {
		t.Fatalf("expected StatusCancelled, got %q", s.Status)
	}

	if _, err := settlement.New("", "pay-1", 1000, "EUR", created); !errors.Is(err, settlement.ErrEmptySettlementID) {
		t.Fatalf("expected ErrEmptySettlementID, got %v", err)
	}
	if _, err := settlement.New("stl-3", "", 1000, "EUR", created); !errors.Is(err, settlement.ErrEmptyPaymentID) {
		t.Fatalf("expected ErrEmptyPaymentID, got %v", err)
	}
	if _, err := settlement.New("stl-4", "pay-4", 0, "EUR", created); !errors.Is(err, settlement.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}
