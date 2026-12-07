// Package domain contains the core accounting domain models.
package domain

import (
	"errors"
	"math/big"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

// Direction identifies which side of a journal posting receives the amount.
type Direction string

const (
	Debit  Direction = "DEBIT"
	Credit Direction = "CREDIT"
)

var (
	ErrEmptyPostings   = errors.New("journal entry requires at least two postings")
	ErrUnbalancedEntry = errors.New("debits and credits must balance")
	ErrNonPositive     = errors.New("posting amount must be positive")
	ErrInvalidDir      = errors.New("invalid posting direction")
)

// Posting records one debit or credit against an account.
type Posting struct {
	AccountID string
	Direction Direction
	Value     money.Money
}

// JournalEntry is an immutable-by-convention, balanced set of postings.
type JournalEntry struct {
	ID         string
	RecordedAt time.Time
	Postings   []Posting
}

// NewJournalEntry validates and constructs a balanced journal entry.
// Amounts are compared in minor units, using arbitrary-precision totals to
// prevent integer overflow while validating large entries.
func NewJournalEntry(id string, recordedAt time.Time, postings []Posting) (JournalEntry, error) {
	if len(postings) < 2 {
		return JournalEntry{}, ErrEmptyPostings
	}

	currency := postings[0].Value.Currency()
	debits := new(big.Int)
	credits := new(big.Int)

	for _, posting := range postings {
		if posting.Value.Currency() != currency {
			return JournalEntry{}, money.ErrCurrencyMismatch
		}
		amount := posting.Value.Amount()
		if amount <= 0 {
			return JournalEntry{}, ErrNonPositive
		}

		switch posting.Direction {
		case Debit:
			debits.Add(debits, big.NewInt(amount))
		case Credit:
			credits.Add(credits, big.NewInt(amount))
		default:
			return JournalEntry{}, ErrInvalidDir
		}
	}

	if debits.Cmp(credits) != 0 {
		return JournalEntry{}, ErrUnbalancedEntry
	}

	copied := make([]Posting, len(postings))
	copy(copied, postings)

	return JournalEntry{
		ID:         id,
		RecordedAt: recordedAt.UTC(),
		Postings:   copied,
	}, nil
}
