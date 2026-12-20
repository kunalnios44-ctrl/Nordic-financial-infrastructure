package ledger

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var (
	ErrNilDatabase       = errors.New("postgres database handle is nil")
	ErrEmptyJournalEntry = errors.New("journal entry id is required")
	ErrDuplicateAccount  = errors.New("account already exists")
)

// PostgresStore persists account balances and journal entries in PostgreSQL.
// The caller owns the *sql.DB lifecycle and must register a PostgreSQL driver.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, ErrNilDatabase
	}
	return &PostgresStore{db: db}, nil
}

// RegisterAccount inserts an account. Account IDs are durable unique keys.
func (s *PostgresStore) RegisterAccount(ctx context.Context, acct account.Account) error {
	if strings.TrimSpace(acct.ID) == "" {
		return account.ErrEmptyAccountID
	}
	if acct.Balance.Currency() != acct.Currency || acct.Balance.Amount() < 0 {
		return money.ErrCurrencyMismatch
	}
	if acct.Status == "" {
		acct.Status = account.StatusActive
	}
	if acct.Status != account.StatusActive && acct.Status != account.StatusFrozen && acct.Status != account.StatusClosed {
		return account.ErrInvalidStatus
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO accounts (id, currency, status, balance_minor) VALUES ($1, $2, $3, $4)`,
		acct.ID, string(acct.Currency), string(acct.Status), acct.Balance.Amount(),
	)
	if isPostgresUniqueViolation(err) {
		return ErrDuplicateAccount
	}
	return err
}

// Account returns the durable account state currently stored in PostgreSQL.
func (s *PostgresStore) Account(ctx context.Context, id string) (account.Account, error) {
	var accountID, currency, status string
	var balance int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, currency, status, balance_minor FROM accounts WHERE id = $1`, strings.TrimSpace(id),
	).Scan(&accountID, &currency, &status, &balance)
	if errors.Is(err, sql.ErrNoRows) {
		return account.Account{}, ErrAccountNotFound
	}
	if err != nil {
		return account.Account{}, err
	}
	value, err := money.New(balance, money.Currency(currency))
	if err != nil {
		return account.Account{}, err
	}
	return account.Account{ID: accountID, Currency: value.Currency(), Status: account.Status(status), Balance: value}, nil
}

// PostEntry atomically stores the journal entry, all journal lines, and updated
// account balances. PostgreSQL's primary key on journal_entries.id is the
// durable idempotency boundary, including concurrent requests and restarts.
func (s *PostgresStore) PostEntry(ctx context.Context, entry domain.JournalEntry) error {
	entry.ID = strings.TrimSpace(entry.ID)
	if entry.ID == "" {
		return ErrEmptyJournalEntry
	}
	validated, err := domain.NewJournalEntry(entry.ID, entry.RecordedAt, entry.Postings)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO journal_entries (id, currency, posted_at) VALUES ($1, $2, $3)`,
		validated.ID, string(validated.Postings[0].Value.Currency()), validated.RecordedAt,
	)
	if isPostgresUniqueViolation(err) {
		return ErrDuplicateEntryID
	}
	if err != nil {
		return err
	}

	// Lock account rows in a stable order to reduce deadlocks between entries
	// that touch the same accounts in different posting orders.
	ids := make([]string, 0, len(validated.Postings))
	seen := make(map[string]struct{}, len(validated.Postings))
	for _, posting := range validated.Postings {
		if _, ok := seen[posting.AccountID]; !ok {
			seen[posting.AccountID] = struct{}{}
			ids = append(ids, posting.AccountID)
		}
	}
	sort.Strings(ids)

	staged := make(map[string]account.Account, len(ids))
	for _, id := range ids {
		var currency, status string
		var balance int64
		err = tx.QueryRowContext(ctx,
			`SELECT currency, status, balance_minor FROM accounts WHERE id = $1 FOR UPDATE`, id,
		).Scan(&currency, &status, &balance)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAccountNotFound
		}
		if err != nil {
			return err
		}
		value, valueErr := money.New(balance, money.Currency(currency))
		if valueErr != nil {
			return valueErr
		}
		staged[id] = account.Account{ID: id, Currency: value.Currency(), Status: account.Status(status), Balance: value}
	}

	for _, posting := range validated.Postings {
		current := staged[posting.AccountID]
		if current.Currency != posting.Value.Currency() {
			return money.ErrCurrencyMismatch
		}
		switch posting.Direction {
		case domain.Debit:
			err = current.Debit(posting.Value.Amount())
		case domain.Credit:
			err = current.Credit(posting.Value.Amount())
		default:
			err = domain.ErrInvalidDir
		}
		if err != nil {
			return err
		}
		staged[posting.AccountID] = current

		_, err = tx.ExecContext(ctx,
			`INSERT INTO journal_lines (entry_id, account_id, side, amount_minor) VALUES ($1, $2, $3, $4)`,
			validated.ID, posting.AccountID, string(posting.Direction), posting.Value.Amount(),
		)
		if err != nil {
			return err
		}
	}

	for _, id := range ids {
		current := staged[id]
		result, updateErr := tx.ExecContext(ctx,
			`UPDATE accounts SET balance_minor = $1, updated_at = NOW() WHERE id = $2`,
			current.Balance.Amount(), id,
		)
		if updateErr != nil {
			return updateErr
		}
		affected, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return rowsErr
		}
		if affected != 1 {
			return ErrAccountNotFound
		}
	}

	return tx.Commit()
}

// postgresStateError is implemented by common PostgreSQL drivers such as pgx.
type postgresStateError interface {
	SQLState() string
}

func isPostgresUniqueViolation(err error) bool {
	var stateErr postgresStateError
	return errors.As(err, &stateErr) && stateErr.SQLState() == "23505"
}

// Keep time imported in this file's public API documentation examples stable.
var _ = time.UTC
