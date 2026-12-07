package payment_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/payment"
)

func TestPayment_SettleAndFinalization(t *testing.T) {
	created := time.Date(2026, 12, 7, 15, 46, 0, 0, time.UTC)
	p, err := payment.New("pay-dk-01", "tx-fi-01", 15000, "DKK", created)
	if err != nil {
		t.Fatalf("unexpected error creating payment: %v", err)
	}
	if p.Status != payment.StatusInitiated {
		t.Fatalf("expected StatusInitiated, got %q", p.Status)
	}

	if err := p.Settle(); err != nil {
		t.Fatalf("unexpected settle error: %v", err)
	}
	if p.Status != payment.StatusSettled {
		t.Fatalf("expected StatusSettled, got %q", p.Status)
	}

	err = p.Reject("late settlement")
	if !errors.Is(err, payment.ErrPaymentFinalized) {
		t.Fatalf("expected ErrPaymentFinalized when rejecting settled payment, got %v", err)
	}
}

func TestPayment_RejectAndValidationErrors(t *testing.T) {
	created := time.Date(2026, 12, 7, 15, 46, 0, 0, time.UTC)

	p, err := payment.New("pay-ch-02", "tx-ch-02", 4500, "CHF", created)
	if err != nil {
		t.Fatalf("unexpected error creating payment: %v", err)
	}

	if err := p.Reject("compliance hold"); err != nil {
		t.Fatalf("unexpected reject error: %v", err)
	}
	if p.Status != payment.StatusRejected || p.RejectReason != "compliance hold" {
		t.Fatalf("unexpected rejected state: %+v", p)
	}

	if _, err := payment.New("pay-3", "", 1000, "SEK", created); !errors.Is(err, payment.ErrEmptyReference) {
		t.Fatalf("expected ErrEmptyReference, got %v", err)
	}
	if _, err := payment.New("pay-4", "tx-4", 0, "SEK", created); !errors.Is(err, payment.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}
