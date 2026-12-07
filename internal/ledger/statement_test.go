package ledger_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func TestBuildStatement_SuccessAndImmutability(t *testing.T) {
	closing, err := money.New(7500, money.SEK)
	if err != nil {
		t.Fatalf("unexpected money error: %v", err)
	}

	rawEntries := []ledger.EntryRecord{
		{
			EntryID:    "entry-101",
			RecordedAt: time.Date(2026, 12, 7, 14, 50, 0, 0, time.UTC),
			Direction:  domain.Credit,
			Amount:     closing,
		},
	}

	stmt, err := ledger.BuildStatement("acct-sek-01", closing, rawEntries)
	if err != nil {
		t.Fatalf("unexpected BuildStatement error: %v", err)
	}

	rawEntries[0].EntryID = "mutated-entry"

	if stmt.AccountID != "acct-sek-01" {
		t.Fatalf("expected account id acct-sek-01, got %q", stmt.AccountID)
	}
	if stmt.ClosingBalance.Amount() != 7500 || stmt.ClosingBalance.Currency() != money.SEK {
		t.Fatalf("unexpected closing balance: %+v", stmt.ClosingBalance)
	}
	if len(stmt.Entries) != 1 || stmt.Entries[0].EntryID != "entry-101" {
		t.Fatalf("expected immutable entry-101, got %+v", stmt.Entries)
	}
}

func TestBuildStatement_ValidationErrors(t *testing.T) {
	closing, err := money.New(1000, money.EUR)
	if err != nil {
		t.Fatalf("unexpected money error: %v", err)
	}

	_, err = ledger.BuildStatement("   ", closing, nil)
	if !errors.Is(err, ledger.ErrEmptyAccountIDForStatement) {
		t.Fatalf("expected ErrEmptyAccountIDForStatement, got %v", err)
	}

	_, err = ledger.BuildStatement("acct-eur-01", money.Money{}, nil)
	if !errors.Is(err, ledger.ErrNilMoney) {
		t.Fatalf("expected ErrNilMoney, got %v", err)
	}
}
