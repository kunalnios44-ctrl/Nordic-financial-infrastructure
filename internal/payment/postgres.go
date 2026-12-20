package payment

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

var (
	ErrNilDatabase         = errors.New("postgres database handle is nil")
	ErrPaymentNotFound     = errors.New("payment not found")
	ErrDuplicatePaymentID  = errors.New("payment id already exists")
	ErrInvalidPaymentState = errors.New("new payment must be in INITIATED state")
)

// PostgresStore persists payments and their lifecycle transitions in PostgreSQL.
// The caller owns the database handle and must register a PostgreSQL driver.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, ErrNilDatabase
	}
	return &PostgresStore{db: db}, nil
}

// Create inserts a new payment. The primary key is the durable duplicate-ID
// boundary, including when multiple callers create the same payment concurrently.
func (s *PostgresStore) Create(ctx context.Context, payment Payment) error {
	validated, err := New(payment.ID, payment.TxID, payment.AmountMinor, payment.Currency, payment.CreatedAt)
	if err != nil {
		return err
	}
	if payment.Status != "" && payment.Status != StatusInitiated {
		return ErrInvalidPaymentState
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO payments (id, transaction_id, amount_minor, currency, created_at, status)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		validated.ID, validated.TxID, validated.AmountMinor, validated.Currency,
		validated.CreatedAt, string(StatusInitiated),
	)
	if isPaymentUniqueViolation(err) {
		return ErrDuplicatePaymentID
	}
	return err
}

// Get returns the durable payment state.
func (s *PostgresStore) Get(ctx context.Context, id string) (Payment, error) {
	var p Payment
	var status string
	var settledAt sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, transaction_id, amount_minor, currency, created_at, status, reject_reason, settled_at
		 FROM payments WHERE id = $1`, strings.TrimSpace(id),
	).Scan(&p.ID, &p.TxID, &p.AmountMinor, &p.Currency, &p.CreatedAt,
		&status, &p.RejectReason, &settledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrPaymentNotFound
	}
	if err != nil {
		return Payment{}, err
	}
	p.Status = Status(status)
	p.CreatedAt = p.CreatedAt.UTC()
	if settledAt.Valid {
		value := settledAt.Time.UTC()
		p.SettledAt = &value
	}
	return p, nil
}

// Settle atomically transitions an initiated payment to SETTLED. The conditional
// update makes concurrent finalization attempts safe across processes.
func (s *PostgresStore) Settle(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return s.finalize(ctx, id,
		`UPDATE payments SET status = $1, settled_at = $2
		 WHERE id = $3 AND status = $4`,
		string(StatusSettled), now, strings.TrimSpace(id), string(StatusInitiated))
}

// Reject atomically transitions an initiated payment to REJECTED.
func (s *PostgresStore) Reject(ctx context.Context, id, reason string) error {
	return s.finalize(ctx, id,
		`UPDATE payments SET status = $1, reject_reason = $2
		 WHERE id = $3 AND status = $4`,
		string(StatusRejected), strings.TrimSpace(reason), strings.TrimSpace(id), string(StatusInitiated))
}

func (s *PostgresStore) finalize(ctx context.Context, id, query string, args ...any) error {
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 1 {
		return nil
	}

	var status string
	err = s.db.QueryRowContext(ctx,
		"SELECT status FROM payments WHERE id = $1", strings.TrimSpace(id),
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPaymentNotFound
	}
	if err != nil {
		return err
	}
	return ErrPaymentFinalized
}

type paymentSQLStateError interface {
	SQLState() string
}

func isPaymentUniqueViolation(err error) bool {
	var stateErr paymentSQLStateError
	return errors.As(err, &stateErr) && stateErr.SQLState() == "23505"
}
