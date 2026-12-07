package transaction_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/transaction"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func TestTransaction_Lifecycle(t *testing.T) {
	created := time.Date(2026, 12, 7, 15, 39, 0, 0, time.UTC)
	amount, err := money.New(25000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected error creating money: %v", err)
	}

	tx, err := transaction.New("tx-fi-01", "acct-fi-100", "acct-se-200", amount, created)
	if err != nil {
		t.Fatalf("unexpected error creating transaction: %v", err)
	}
	if tx.Status != transaction.StatusPending {
		t.Fatalf("expected StatusPending, got %q", tx.Status)
	}
	if tx.Amount.Currency() != money.SEK {
		t.Fatalf("expected currency SEK, got %q", tx.Amount.Currency())
	}

	if err := tx.Complete(); err != nil {
		t.Fatalf("unexpected complete error: %v", err)
	}
	if tx.Status != transaction.StatusCompleted {
		t.Fatalf("expected StatusCompleted, got %q", tx.Status)
	}

	err = tx.Fail()
	if !errors.Is(err, transaction.ErrFinalStatus) {
		t.Fatalf("expected ErrFinalStatus when failing completed tx, got %v", err)
	}
}

func TestTransaction_ValidationErrors(t *testing.T) {
	created := time.Date(2026, 12, 7, 15, 39, 0, 0, time.UTC)
	validAmount, err := money.New(1000, money.EUR)
	if err != nil {
		t.Fatalf("unexpected error creating money: %v", err)
	}
	zeroAmount, err := money.New(0, money.DKK)
	if err != nil {
		t.Fatalf("unexpected error creating zero amount: %v", err)
	}
	unsupportedCurrency, err := money.New(500, money.Currency(""))
	if !errors.Is(err, money.ErrUnsupportedCurrency) {
		t.Fatalf("expected ErrUnsupportedCurrency for empty currency, got %v", err)
	}
	_ = unsupportedCurrency

	if _, err := transaction.New("tx-2", "same-acct", "same-acct", validAmount, created); !errors.Is(err, transaction.ErrSameAccount) {
		t.Fatalf("expected ErrSameAccount, got %v", err)
	}
	if _, err := transaction.New("tx-3", "a1", "a2", zeroAmount, created); !errors.Is(err, transaction.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
	if _, err := transaction.New("tx-4", "a1", "a2", validAmount, created); err != nil {
		t.Fatalf("expected valid EUR transaction, got %v", err)
	}
}
