package ledger_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func TestReconcileStatement_Balanced(t *testing.T) {
	opening, err := money.New(5000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected opening money error: %v", err)
	}
	creditAmt, err := money.New(3000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected credit money error: %v", err)
	}
	debitAmt, err := money.New(2000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected debit money error: %v", err)
	}
	closing, err := money.New(6000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected closing money error: %v", err)
	}

	stmt, err := ledger.BuildStatement("acct-sek-10", closing, []ledger.EntryRecord{
		{
			EntryID:    "e-1",
			RecordedAt: time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC),
			Direction:  domain.Credit,
			Amount:     creditAmt,
		},
		{
			EntryID:    "e-2",
			RecordedAt: time.Date(2026, 12, 7, 15, 1, 0, 0, time.UTC),
			Direction:  domain.Debit,
			Amount:     debitAmt,
		},
	})
	if err != nil {
		t.Fatalf("unexpected BuildStatement error: %v", err)
	}

	if err := ledger.ReconcileStatement(opening, stmt); err != nil {
		t.Fatalf("expected reconciliation success, got %v", err)
	}
}

func TestReconcileStatement_MismatchAndCurrencyError(t *testing.T) {
	openingSEK, err := money.New(5000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected opening money error: %v", err)
	}
	wrongClosingSEK, err := money.New(9999, money.SEK)
	if err != nil {
		t.Fatalf("unexpected closing money error: %v", err)
	}

	stmtMismatch, err := ledger.BuildStatement("acct-sek-11", wrongClosingSEK, nil)
	if err != nil {
		t.Fatalf("unexpected BuildStatement error: %v", err)
	}

	err = ledger.ReconcileStatement(openingSEK, stmtMismatch)
	if !errors.Is(err, ledger.ErrReconciliationMismatch) {
		t.Fatalf("expected ErrReconciliationMismatch, got %v", err)
	}

	openingEUR, err := money.New(5000, money.EUR)
	if err != nil {
		t.Fatalf("unexpected opening EUR error: %v", err)
	}
	err = ledger.ReconcileStatement(openingEUR, stmtMismatch)
	if !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
	}
}
