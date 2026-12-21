// Package paymentflow coordinates a payment, transaction, ledger posting,
// and outbox event in one PostgreSQL transaction.
package paymentflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var (
	ErrNilDatabase    = errors.New("payment flow database is nil")
	ErrInvalidRequest = errors.New("payment flow identifiers and account references are required")
	ErrSameAccount    = errors.New("source and destination accounts must differ")
	ErrInvalidAmount  = errors.New("payment amount must be positive")
)

// Request describes an internal, same-currency account transfer. All identifiers
// are caller-generated stable IDs; their database primary keys prevent replay.
type Request struct {
	PaymentID       string
	TransactionID   string
	JournalEntryID  string
	OutboxEventID   string
	FromAccountID   string
	ToAccountID     string
	AmountMinor     int64
	Currency        money.Currency
	CreatedAt       time.Time
}

// PostgresStore owns no connection lifecycle; the caller manages db.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, ErrNilDatabase
	}
	return &PostgresStore{db: db}, nil
}

// Transfer commits the payment, transaction, balanced journal, account balances,
// and outbox event together. A failed statement rolls back every write.
const maxTransferAttempts = 4

// Transfer retries the complete transaction after PostgreSQL serialization
// failures and deadlocks. Every attempt starts a fresh transaction.
func (s *PostgresStore) Transfer(ctx context.Context, request Request) error {
	if request.CreatedAt.IsZero() { request.CreatedAt = time.Now().UTC() }
	for attempt := 1; attempt <= maxTransferAttempts; attempt++ {
		err := s.transferOnce(ctx, request)
		if err == nil { return nil }
		if !isRetryableTransactionError(err) || attempt == maxTransferAttempts { return err }
		timer := time.NewTimer(time.Duration(1<<(attempt-1)) * 10 * time.Millisecond)
		select {
		case <-ctx.Done():
			if !timer.Stop() { <-timer.C }
			return fmt.Errorf("retry payment transfer: %w", ctx.Err())
		case <-timer.C:
		}
	}
	return errors.New("payment transfer retry limit reached")
}

func isRetryableTransactionError(err error) bool {
	var stateError interface{ SQLState() string }
	if !errors.As(err, &stateError) { return false }
	switch stateError.SQLState() {
	case "40001", "40P01": return true
	default: return false
	}
}

func (s *PostgresStore) transferOnce(ctx context.Context, request Request) error {
	r, entry, err := validate(request)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("begin payment transfer: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Insert both business records first. Their primary keys are durable
	// idempotency boundaries: a replay cannot post the ledger a second time.
	_, err = tx.ExecContext(ctx, `INSERT INTO payments
		(id, transaction_id, amount_minor, currency, created_at, status)
		VALUES ($1, $2, $3, $4, $5, 'INITIATED')`,
		r.PaymentID, r.TransactionID, r.AmountMinor, string(r.Currency), r.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert payment: %w", err)
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO transactions
		(id, from_account, to_account, amount_minor, currency, created_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'PENDING')`,
		r.TransactionID, r.FromAccountID, r.ToAccountID, r.AmountMinor, string(r.Currency), r.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}

	// Lock account rows in a stable order to avoid opposite-direction transfer
	// deadlocks, while serializing concurrent balance changes for these accounts.
	ids := []string{r.FromAccountID, r.ToAccountID}
	sort.Strings(ids)
	accounts := make(map[string]account.Account, 2)
	for _, id := range ids {
		var currency, status string
		var balance int64
		err = tx.QueryRowContext(ctx,
			`SELECT currency, status, balance_minor FROM accounts WHERE id = $1 FOR UPDATE`, id,
		).Scan(&currency, &status, &balance)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("lock account %q: %w", id, account.ErrEmptyAccountID)
		}
		if err != nil {
			return fmt.Errorf("lock account %q: %w", id, err)
		}
		value, valueErr := money.New(balance, money.Currency(currency))
		if valueErr != nil {
			return fmt.Errorf("read account %q balance: %w", id, valueErr)
		}
		accounts[id] = account.Account{ID: id, Currency: value.Currency(), Status: account.Status(status), Balance: value}
	}

	source, destination := accounts[r.FromAccountID], accounts[r.ToAccountID]
	if source.Currency != r.Currency || destination.Currency != r.Currency {
		return money.ErrCurrencyMismatch
	}
	if err := source.Debit(r.AmountMinor); err != nil {
		return fmt.Errorf("debit source account: %w", err)
	}
	if err := destination.Credit(r.AmountMinor); err != nil {
		return fmt.Errorf("credit destination account: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO journal_entries (id, currency, posted_at) VALUES ($1, $2, $3)`,
		entry.ID, string(r.Currency), r.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert journal entry: %w", err)
	}
	for _, posting := range entry.Postings {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO journal_lines (entry_id, account_id, side, amount_minor)
			 VALUES ($1, $2, $3, $4)`,
			entry.ID, posting.AccountID, string(posting.Direction), posting.Value.Amount())
		if err != nil {
			return fmt.Errorf("insert journal line: %w", err)
		}
	}

	for _, updated := range []account.Account{source, destination} {
		result, updateErr := tx.ExecContext(ctx,
			`UPDATE accounts SET balance_minor = $1, updated_at = NOW() WHERE id = $2`,
			updated.Balance.Amount(), updated.ID)
		if updateErr != nil {
			return fmt.Errorf("update account %q balance: %w", updated.ID, updateErr)
		}
		affected, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return fmt.Errorf("check account %q update: %w", updated.ID, rowsErr)
		}
		if affected != 1 {
			return fmt.Errorf("update account %q: account row disappeared", updated.ID)
		}
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE payments SET status = 'SETTLED', settled_at = $1 WHERE id = $2 AND status = 'INITIATED'`,
		r.CreatedAt, r.PaymentID)
	if err != nil {
		return fmt.Errorf("settle payment: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE transactions SET status = 'COMPLETED' WHERE id = $1 AND status = 'PENDING'`,
		r.TransactionID)
	if err != nil {
		return fmt.Errorf("complete transaction: %w", err)
	}

	payload, err := json.Marshal(struct {
		EventID        string `json:"event_id"`
		PaymentID      string `json:"payment_id"`
		TransactionID  string `json:"transaction_id"`
		JournalEntryID string `json:"journal_entry_id"`
		AmountMinor    int64  `json:"amount_minor"`
		Currency       string `json:"currency"`
		FromAccountID  string `json:"from_account_id"`
		ToAccountID    string `json:"to_account_id"`
	}{
		EventID: r.OutboxEventID, PaymentID: r.PaymentID, TransactionID: r.TransactionID,
		JournalEntryID: r.JournalEntryID, AmountMinor: r.AmountMinor, Currency: string(r.Currency),
		FromAccountID: r.FromAccountID, ToAccountID: r.ToAccountID,
	})
	if err != nil {
		return fmt.Errorf("encode payment event: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox_events
		(id, event_type, topic, payload, status, created_at)
		VALUES ($1, $2, $2, $3, 'PENDING', $4)`,
		r.OutboxEventID, "payment.transfer.completed", string(payload), r.CreatedAt)
	if err != nil {
		return fmt.Errorf("enqueue payment event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit payment transfer: %w", err)
	}
	return nil
}

func validate(request Request) (Request, domain.JournalEntry, error) {
	r := request
	r.PaymentID = strings.TrimSpace(r.PaymentID)
	r.TransactionID = strings.TrimSpace(r.TransactionID)
	r.JournalEntryID = strings.TrimSpace(r.JournalEntryID)
	r.OutboxEventID = strings.TrimSpace(r.OutboxEventID)
	r.FromAccountID = strings.TrimSpace(r.FromAccountID)
	r.ToAccountID = strings.TrimSpace(r.ToAccountID)
	if r.PaymentID == "" || r.TransactionID == "" || r.JournalEntryID == "" ||
		r.OutboxEventID == "" || r.FromAccountID == "" || r.ToAccountID == "" {
		return Request{}, domain.JournalEntry{}, ErrInvalidRequest
	}
	if r.FromAccountID == r.ToAccountID {
		return Request{}, domain.JournalEntry{}, ErrSameAccount
	}
	if r.AmountMinor <= 0 {
		return Request{}, domain.JournalEntry{}, ErrInvalidAmount
	}
	if _, err := money.New(r.AmountMinor, r.Currency); err != nil {
		return Request{}, domain.JournalEntry{}, err
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	} else {
		r.CreatedAt = r.CreatedAt.UTC()
	}
	amount, err := money.New(r.AmountMinor, r.Currency)
	if err != nil {
		return Request{}, domain.JournalEntry{}, err
	}
	entry, err := domain.NewJournalEntry(r.JournalEntryID, r.CreatedAt, []domain.Posting{
		{AccountID: r.FromAccountID, Direction: domain.Debit, Value: amount},
		{AccountID: r.ToAccountID, Direction: domain.Credit, Value: amount},
	})
	if err != nil {
		return Request{}, domain.JournalEntry{}, err
	}
	return r, entry, nil
}
