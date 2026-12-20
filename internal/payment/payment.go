package payment

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusInitiated Status = "INITIATED"
	StatusSettled   Status = "SETTLED"
	StatusRejected  Status = "REJECTED"
)

var (
	ErrEmptyPaymentID   = errors.New("payment id is required")
	ErrEmptyReference   = errors.New("transaction reference is required")
	ErrInvalidAmount    = errors.New("payment amount must be positive")
	ErrEmptyCurrency    = errors.New("currency code is required")
	ErrPaymentFinalized = errors.New("payment is already finalized")
)

type Payment struct {
	ID           string
	TxID         string
	AmountMinor  int64
	Currency     string
	CreatedAt    time.Time
	Status       Status
	RejectReason string
	SettledAt    *time.Time
}

func New(id, txID string, amountMinor int64, currency string, createdAt time.Time) (Payment, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Payment{}, ErrEmptyPaymentID
	}
	trimmedTx := strings.TrimSpace(txID)
	if trimmedTx == "" {
		return Payment{}, ErrEmptyReference
	}
	if amountMinor <= 0 {
		return Payment{}, ErrInvalidAmount
	}
	curr := strings.ToUpper(strings.TrimSpace(currency))
	if curr == "" {
		return Payment{}, ErrEmptyCurrency
	}
	return Payment{
		ID: trimmedID, TxID: trimmedTx, AmountMinor: amountMinor,
		Currency: curr, CreatedAt: createdAt.UTC(), Status: StatusInitiated,
	}, nil
}

func (p *Payment) Settle() error {
	if p.Status != StatusInitiated {
		return ErrPaymentFinalized
	}
	p.Status = StatusSettled
	now := time.Now().UTC()
	p.SettledAt = &now
	return nil
}

func (p *Payment) Reject(reason string) error {
	if p.Status != StatusInitiated {
		return ErrPaymentFinalized
	}
	p.Status = StatusRejected
	p.RejectReason = strings.TrimSpace(reason)
	return nil
}
