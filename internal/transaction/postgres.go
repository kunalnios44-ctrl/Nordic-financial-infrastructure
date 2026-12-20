package transaction

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var (
	ErrNilDatabase         = errors.New("postgres database handle is nil")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrDuplicateID         = errors.New("transaction id already exists")
	ErrInvalidInitialState = errors.New("new transaction must be in PENDING state")
)

// PostgresStore persists transaction records and guarded lifecycle transitions.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, ErrNilDatabase
	}
	return &PostgresStore{db: db}, nil
}

// Create persists a new pending transaction. The primary key prevents duplicate
// IDs even when multiple application instances attempt the insert concurrently.
func (s *PostgresStore) Create(ctx context.Context, tx Transaction) error {
	validated, err := New(tx.ID, tx.FromAccount, tx.ToAccount, tx.Amount, tx.CreatedAt)
	if err != nil {
		return err
	}
	if tx.Status != "" && tx.Status != StatusPending {
		return ErrInvalidInitialState
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO transactions
			(id, from_account, to_account, amount_minor, currency, created_at, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		validated.ID, validated.FromAccount, validated.ToAccount,
		validated.Amount.Amount(), string(validated.Amount.Currency()),
		validated.CreatedAt, string(StatusPending),
	)
	if isTransactionUniqueViolation(err) {
		return ErrDuplicateID
	}
	return err
}

// Get loads a transaction and reconstructs its validated Money value.
func (s *PostgresStore) Get(ctx context.Context, id string) (Transaction, error) {
	var tx Transaction
	var amount int64
	var currency string
	var status string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, from_account, to_account, amount_minor, currency, created_at, status
		 FROM transactions WHERE id = $1`, strings.TrimSpace(id),
	).Scan(&tx.ID, &tx.FromAccount, &tx.ToAccount, &amount, &currency, &tx.CreatedAt, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrTransactionNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	tx.Amount, err = money.New(amount, money.Currency(currency))
	if err != nil {
		return Transaction{}, err
	}
	tx.CreatedAt = tx.CreatedAt.UTC()
	tx.Status = Status(status)
	return tx, nil
}

// Complete atomically transitions a pending transaction to completed.
func (s *PostgresStore) Complete(ctx context.Context, id string) error {
	return s.finalize(ctx, id, StatusCompleted)
}

// Fail atomically transitions a pending transaction to failed.
func (s *PostgresStore) Fail(ctx context.Context, id string) error {
	return s.finalize(ctx, id, StatusFailed)
}

func (s *PostgresStore) finalize(ctx context.Context, id string, next Status) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE transactions SET status = $1
		 WHERE id = $2 AND status = $3`,
		string(next), strings.TrimSpace(id), string(StatusPending),
	)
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
		"SELECT status FROM transactions WHERE id = $1", strings.TrimSpace(id),
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTransactionNotFound
	}
	if err != nil {
		return err
	}
	return ErrFinalStatus
}

type transactionSQLStateError interface {
	SQLState() string
}

func isTransactionUniqueViolation(err error) bool {
	var stateErr transactionSQLStateError
	return errors.As(err, &stateErr) && stateErr.SQLState() == "23505"
}
