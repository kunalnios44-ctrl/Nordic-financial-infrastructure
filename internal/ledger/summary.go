package ledger

import (
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

// LedgerSummary contains debit, credit, and net movement totals in minor units.
type LedgerSummary struct {
	Currency     money.Currency
	TotalDebits  int64
	TotalCredits int64
	NetMovement  int64
	EntryCount   int
}

// SummarizeEntries calculates totals for one currency without allowing int64 overflow.
func SummarizeEntries(currency money.Currency, entries []EntryRecord) (LedgerSummary, error) {
	debits, err := money.New(0, currency)
	if err != nil {
		return LedgerSummary{}, err
	}
	credits, err := money.New(0, currency)
	if err != nil {
		return LedgerSummary{}, err
	}

	for _, entry := range entries {
		if entry.Amount.Currency() != currency {
			return LedgerSummary{}, money.ErrCurrencyMismatch
		}
		if entry.Amount.Amount() <= 0 {
			return LedgerSummary{}, domain.ErrNonPositive
		}

		switch entry.Direction {
		case domain.Debit:
			debits, err = debits.Add(entry.Amount)
		case domain.Credit:
			credits, err = credits.Add(entry.Amount)
		default:
			return LedgerSummary{}, domain.ErrInvalidDir
		}
		if err != nil {
			return LedgerSummary{}, err
		}
	}

	net, err := credits.Sub(debits)
	if err != nil {
		return LedgerSummary{}, err
	}

	return LedgerSummary{
		Currency:     currency,
		TotalDebits:  debits.Amount(),
		TotalCredits: credits.Amount(),
		NetMovement:  net.Amount(),
		EntryCount:   len(entries),
	}, nil
}
