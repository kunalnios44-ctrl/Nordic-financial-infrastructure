package transaction

import (
	"errors"
	"strings"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
)

var (
	ErrEmptyTransactionID = errors.New("transaction id is required")
	ErrSameAccount        = errors.New("source and destination accounts must differ")
	ErrEmptyAccountRef    = errors.New("source and destination accounts are required")
	ErrInvalidAmount      = errors.New("transaction amount must be positive")
	ErrFinalStatus        = errors.New("transaction is already finalized")
)

type Transaction struct {
	ID          string
	FromAccount string
	ToAccount   string
	Amount      money.Money
	CreatedAt   time.Time
	Status      Status
}

func New(id, fromAccount, toAccount string, amount money.Money, createdAt time.Time) (Transaction, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Transaction{}, ErrEmptyTransactionID
	}

	from := strings.TrimSpace(fromAccount)
	to := strings.TrimSpace(toAccount)
	if from == "" || to == "" {
		return Transaction{}, ErrEmptyAccountRef
	}
	if from == to {
		return Transaction{}, ErrSameAccount
	}

	if _, err := money.New(0, amount.Currency()); err != nil {
		return Transaction{}, err
	}
	if amount.Amount() <= 0 {
		return Transaction{}, ErrInvalidAmount
	}

	return Transaction{
		ID:          trimmedID,
		FromAccount: from,
		ToAccount:   to,
		Amount:      amount,
		CreatedAt:   createdAt.UTC(),
		Status:      StatusPending,
	}, nil
}

func (t *Transaction) Complete() error {
	if t.Status != StatusPending {
		return ErrFinalStatus
	}
	t.Status = StatusCompleted
	return nil
}

func (t *Transaction) Fail() error {
	if t.Status != StatusPending {
		return ErrFinalStatus
	}
	t.Status = StatusFailed
	return nil
}
