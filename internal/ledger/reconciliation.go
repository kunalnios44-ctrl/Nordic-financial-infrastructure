package ledger

import (
	"errors"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var ErrReconciliationMismatch = errors.New("statement closing balance does not match computed net amount")

func ReconcileStatement(openingBalance money.Money, stmt Statement) error {
	if openingBalance.Currency() != stmt.ClosingBalance.Currency() {
		return money.ErrCurrencyMismatch
	}

	net := openingBalance
	for _, entry := range stmt.Entries {
		if entry.Amount.Currency() != openingBalance.Currency() {
			return money.ErrCurrencyMismatch
		}

		var err error
		switch entry.Direction {
		case domain.Credit:
			net, err = net.Add(entry.Amount)
		case domain.Debit:
			net, err = net.Sub(entry.Amount)
		default:
			return domain.ErrInvalidDir
		}
		if err != nil {
			return err
		}
	}

	if net.Amount() != stmt.ClosingBalance.Amount() {
		return ErrReconciliationMismatch
	}
	return nil
}
