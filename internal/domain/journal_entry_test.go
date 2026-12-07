package domain

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func mustMoney(t *testing.T, amount int64, currency money.Currency) money.Money {
	t.Helper()
	value, err := money.New(amount, currency)
	if err != nil {
		t.Fatalf("money.New() error = %v", err)
	}
	return value
}

func TestNewJournalEntryAcceptsBalancedPostings(t *testing.T) {
	recordedAt := time.Date(2026, 12, 7, 14, 0, 0, 0, time.FixedZone("CET", 3600))
	postings := []Posting{
		{AccountID: "cash", Direction: Debit, Value: mustMoney(t, 1500, money.EUR)},
		{AccountID: "revenue", Direction: Credit, Value: mustMoney(t, 1500, money.EUR)},
	}

	entry, err := NewJournalEntry("journal-1", recordedAt, postings)
	if err != nil {
		t.Fatalf("NewJournalEntry() error = %v", err)
	}
	if entry.ID != "journal-1" {
		t.Errorf("ID = %q, want journal-1", entry.ID)
	}
	if entry.RecordedAt.Location() != time.UTC {
		t.Errorf("RecordedAt location = %v, want UTC", entry.RecordedAt.Location())
	}
	if len(entry.Postings) != 2 {
		t.Fatalf("postings length = %d, want 2", len(entry.Postings))
	}

	postings[0].AccountID = "mutated"
	if entry.Postings[0].AccountID != "cash" {
		t.Error("entry postings must not share the caller's slice")
	}
}

func TestNewJournalEntryRejectsTooFewPostings(t *testing.T) {
	_, err := NewJournalEntry("journal-1", time.Time{}, []Posting{
		{Direction: Debit, Value: mustMoney(t, 100, money.EUR)},
	})
	if !errors.Is(err, ErrEmptyPostings) {
		t.Fatalf("error = %v, want ErrEmptyPostings", err)
	}
}

func TestNewJournalEntryRejectsCurrencyMismatch(t *testing.T) {
	_, err := NewJournalEntry("journal-1", time.Time{}, []Posting{
		{Direction: Debit, Value: mustMoney(t, 100, money.EUR)},
		{Direction: Credit, Value: mustMoney(t, 100, money.SEK)},
	})
	if !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("error = %v, want ErrCurrencyMismatch", err)
	}
}

func TestNewJournalEntryRejectsNonPositiveAmount(t *testing.T) {
	for _, amount := range []int64{0, -1} {
		_, err := NewJournalEntry("journal-1", time.Time{}, []Posting{
			{Direction: Debit, Value: mustMoney(t, amount, money.EUR)},
			{Direction: Credit, Value: mustMoney(t, 1, money.EUR)},
		})
		if !errors.Is(err, ErrNonPositive) {
			t.Errorf("amount %d: error = %v, want ErrNonPositive", amount, err)
		}
	}
}

func TestNewJournalEntryRejectsInvalidDirection(t *testing.T) {
	_, err := NewJournalEntry("journal-1", time.Time{}, []Posting{
		{Direction: Direction("SIDEWAYS"), Value: mustMoney(t, 100, money.EUR)},
		{Direction: Credit, Value: mustMoney(t, 100, money.EUR)},
	})
	if !errors.Is(err, ErrInvalidDir) {
		t.Fatalf("error = %v, want ErrInvalidDir", err)
	}
}

func TestNewJournalEntryRejectsUnbalancedEntry(t *testing.T) {
	_, err := NewJournalEntry("journal-1", time.Time{}, []Posting{
		{Direction: Debit, Value: mustMoney(t, 101, money.EUR)},
		{Direction: Credit, Value: mustMoney(t, 100, money.EUR)},
	})
	if !errors.Is(err, ErrUnbalancedEntry) {
		t.Fatalf("error = %v, want ErrUnbalancedEntry", err)
	}
}

func TestNewJournalEntryDoesNotOverflowTotals(t *testing.T) {
	// Both sides exceed int64 when summed, but they still balance exactly.
	half := int64(math.MaxInt64)
	postings := []Posting{
		{Direction: Debit, Value: mustMoney(t, half, money.EUR)},
		{Direction: Debit, Value: mustMoney(t, half, money.EUR)},
		{Direction: Credit, Value: mustMoney(t, half, money.EUR)},
		{Direction: Credit, Value: mustMoney(t, half, money.EUR)},
	}
	if _, err := NewJournalEntry("journal-overflow", time.Time{}, postings); err != nil {
		t.Fatalf("NewJournalEntry() rejected balanced large totals: %v", err)
	}
}
