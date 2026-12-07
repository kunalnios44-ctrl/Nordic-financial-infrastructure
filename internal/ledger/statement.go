package ledger

import (
	"errors"
	"strings"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var (
	ErrEmptyAccountIDForStatement = errors.New("account id is required for statement")
	ErrNilMoney                   = errors.New("closing balance currency is empty")
)

type EntryRecord struct {
	EntryID    string
	RecordedAt time.Time
	Direction  domain.Direction
	Amount     money.Money
}

type Statement struct {
	AccountID      string
	ClosingBalance money.Money
	Entries        []EntryRecord
}

func BuildStatement(accountID string, closingBalance money.Money, entries []EntryRecord) (Statement, error) {
	trimmedID := strings.TrimSpace(accountID)
	if trimmedID == "" {
		return Statement{}, ErrEmptyAccountIDForStatement
	}
	if closingBalance.Currency() == "" {
		return Statement{}, ErrNilMoney
	}

	copied := make([]EntryRecord, len(entries))
	for i, e := range entries {
		copied[i] = EntryRecord{
			EntryID:    strings.TrimSpace(e.EntryID),
			RecordedAt: e.RecordedAt.UTC(),
			Direction:  e.Direction,
			Amount:     e.Amount,
		}
	}

	return Statement{
		AccountID:      trimmedID,
		ClosingBalance: closingBalance,
		Entries:        copied,
	}, nil
}
