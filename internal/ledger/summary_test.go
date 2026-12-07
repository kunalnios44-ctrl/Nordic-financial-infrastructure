package ledger_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func TestSummarizeEntries_TotalsAndNetMovement(t *testing.T) {
	creditAmt, err := money.New(8000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected credit money error: %v", err)
	}
	debitAmt, err := money.New(3000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected debit money error: %v", err)
	}

	summary, err := ledger.SummarizeEntries(money.SEK, []ledger.EntryRecord{
		{
			EntryID:    "s-1",
			RecordedAt: time.Date(2026, 12, 7, 15, 20, 0, 0, time.UTC),
			Direction:  domain.Credit,
			Amount:     creditAmt,
		},
		{
			EntryID:    "s-2",
			RecordedAt: time.Date(2026, 12, 7, 15, 21, 0, 0, time.UTC),
			Direction:  domain.Debit,
			Amount:     debitAmt,
		},
	})
	if err != nil {
		t.Fatalf("unexpected SummarizeEntries error: %v", err)
	}

	if summary.Currency != money.SEK {
		t.Fatalf("expected currency SEK, got %q", summary.Currency)
	}
	if summary.TotalCredits != 8000 || summary.TotalDebits != 3000 {
		t.Fatalf("unexpected totals: %+v", summary)
	}
	if summary.NetMovement != 5000 || summary.EntryCount != 2 {
		t.Fatalf("unexpected net/count: %+v", summary)
	}
}

func TestSummarizeEntries_CurrencyMismatch(t *testing.T) {
	eurAmt, err := money.New(1000, money.EUR)
	if err != nil {
		t.Fatalf("unexpected EUR money error: %v", err)
	}

	_, err = ledger.SummarizeEntries(money.SEK, []ledger.EntryRecord{
		{
			EntryID:    "s-mismatch",
			RecordedAt: time.Date(2026, 12, 7, 15, 22, 0, 0, time.UTC),
			Direction:  domain.Credit,
			Amount:     eurAmt,
		},
	})
	if !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
	}
}

func TestSummarizeEntries_InvalidDirection(t *testing.T) {
	amount, err := money.New(1000, money.SEK)
	if err != nil {
		t.Fatalf("unexpected money error: %v", err)
	}

	_, err = ledger.SummarizeEntries(money.SEK, []ledger.EntryRecord{
		{
			EntryID:   "s-invalid-direction",
			Direction: domain.Direction("UNKNOWN"),
			Amount:    amount,
		},
	})
	if !errors.Is(err, domain.ErrInvalidDir) {
		t.Fatalf("expected ErrInvalidDir, got %v", err)
	}
}

func TestSummarizeEntries_Overflow(t *testing.T) {
	maxAmount, err := money.New(math.MaxInt64, money.SEK)
	if err != nil {
		t.Fatalf("unexpected max money error: %v", err)
	}
	oneUnit, err := money.New(1, money.SEK)
	if err != nil {
		t.Fatalf("unexpected one-unit money error: %v", err)
	}

	_, err = ledger.SummarizeEntries(money.SEK, []ledger.EntryRecord{
		{
			EntryID:   "s-max",
			Direction: domain.Credit,
			Amount:    maxAmount,
		},
		{
			EntryID:   "s-overflow",
			Direction: domain.Credit,
			Amount:    oneUnit,
		},
	})
	if !errors.Is(err, money.ErrOverflow) {
		t.Fatalf("expected ErrOverflow, got %v", err)
	}
}
