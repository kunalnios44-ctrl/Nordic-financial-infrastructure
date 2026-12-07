package settlement

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusSettled   Status = "SETTLED"
	StatusCancelled Status = "CANCELLED"
)

var (
	ErrEmptySettlementID = errors.New("settlement id is required")
	ErrEmptyPaymentID    = errors.New("payment id is required")
	ErrInvalidAmount     = errors.New("settlement amount must be positive")
	ErrEmptyCurrency     = errors.New("currency code is required")
	ErrAlreadyFinalized  = errors.New("settlement is already finalized")
)

type Settlement struct {
	ID          string
	PaymentID   string
	AmountMinor int64
	Currency    string
	CreatedAt   time.Time
	SettledAt   *time.Time
	Status      Status
}

func New(id, paymentID string, amountMinor int64, currency string, createdAt time.Time) (Settlement, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Settlement{}, ErrEmptySettlementID
	}

	trimmedPaymentID := strings.TrimSpace(paymentID)
	if trimmedPaymentID == "" {
		return Settlement{}, ErrEmptyPaymentID
	}

	if amountMinor <= 0 {
		return Settlement{}, ErrInvalidAmount
	}

	curr := strings.ToUpper(strings.TrimSpace(currency))
	if curr == "" {
		return Settlement{}, ErrEmptyCurrency
	}

	return Settlement{
		ID:          trimmedID,
		PaymentID:   trimmedPaymentID,
		AmountMinor: amountMinor,
		Currency:    curr,
		CreatedAt:   createdAt.UTC(),
		Status:      StatusPending,
	}, nil
}

func (s *Settlement) MarkSettled(settledAt time.Time) error {
	if s.Status != StatusPending {
		return ErrAlreadyFinalized
	}
	utcTime := settledAt.UTC()
	s.SettledAt = &utcTime
	s.Status = StatusSettled
	return nil
}

func (s *Settlement) Cancel() error {
	if s.Status != StatusPending {
		return ErrAlreadyFinalized
	}
	s.Status = StatusCancelled
	return nil
}
