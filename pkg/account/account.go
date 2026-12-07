// Package account provides currency-safe account balance operations.
package account

import (
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

// Status represents the lifecycle state of an account.
type Status string

const (
	StatusActive Status = "ACTIVE"
	StatusFrozen Status = "FROZEN"
	StatusClosed Status = "CLOSED"
)

var (
	ErrEmptyAccountID   = errors.New("account id is required")
	ErrInvalidStatus    = errors.New("invalid account status")
	ErrAccountInactive  = errors.New("account is not active")
	ErrInsufficientFund = errors.New("insufficient funds for debit")
	ErrNonPositive      = errors.New("account amount must be positive")
)

// Account holds an account's identity, currency, status, and balance.
type Account struct {
	ID       string
	Currency money.Currency
	Status   Status
	Balance  money.Money
}

// New creates an active account with a non-negative initial balance.
func New(id string, currency money.Currency, initialAmount int64) (Account, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Account{}, ErrEmptyAccountID
	}
	if initialAmount < 0 {
		return Account{}, ErrNonPositive
	}

	balance, err := money.New(initialAmount, currency)
	if err != nil {
		return Account{}, err
	}

	return Account{
		ID:       trimmedID,
		Currency: currency,
		Status:   StatusActive,
		Balance:  balance,
	}, nil
}

// Credit adds a strictly positive amount to an active account.
func (a *Account) Credit(amount int64) error {
	if a.Status != StatusActive {
		return ErrAccountInactive
	}

	delta, err := money.New(amount, a.Currency)
	if err != nil {
		return err
	}
	if delta.Amount() <= 0 {
		return ErrNonPositive
	}

	updated, err := a.Balance.Add(delta)
	if err != nil {
		return err
	}
	a.Balance = updated
	return nil
}

// Debit subtracts a strictly positive amount from an active account.
func (a *Account) Debit(amount int64) error {
	if a.Status != StatusActive {
		return ErrAccountInactive
	}

	delta, err := money.New(amount, a.Currency)
	if err != nil {
		return err
	}
	if delta.Amount() <= 0 {
		return ErrNonPositive
	}
	if a.Balance.Amount() < delta.Amount() {
		return ErrInsufficientFund
	}

	updated, err := a.Balance.Sub(delta)
	if err != nil {
		return err
	}
	a.Balance = updated
	return nil
}
