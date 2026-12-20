package ledger_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func openPostgresIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set; skipping PostgreSQL integration test")
	}

	db, err := sql.Open(stdlib.DriverName, dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	if err := postgresmigrations.Run(ctx, db); err != nil {
		t.Fatalf("apply PostgreSQL migrations: %v", err)
	}
	return db
}

func TestPostgresStoreIntegration(t *testing.T) {
	db := openPostgresIntegrationDB(t)
	store, err := ledger.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	prefix := fmt.Sprintf("it-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix+"-source", prefix+"-destination"
	source, err := account.New(sourceID, money.SEK, 1000)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := account.New(destinationID, money.SEK, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RegisterAccount(ctx, source); err != nil {
		t.Fatalf("register source account: %v", err)
	}
	if err := store.RegisterAccount(ctx, destination); err != nil {
		t.Fatalf("register destination account: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM journal_entries WHERE id LIKE $1", prefix+"-%")
		_, _ = db.ExecContext(context.Background(), "DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
	})

	amount, err := money.New(300, money.SEK)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := domain.NewJournalEntry(prefix+"-transfer", time.Now().UTC(), []domain.Posting{
		{AccountID: sourceID, Direction: domain.Debit, Value: amount},
		{AccountID: destinationID, Direction: domain.Credit, Value: amount},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.PostEntry(ctx, entry); err != nil {
		t.Fatalf("post balanced entry: %v", err)
	}
	if err := store.PostEntry(ctx, entry); !errors.Is(err, ledger.ErrDuplicateEntryID) {
		t.Fatalf("duplicate post error = %v, want ErrDuplicateEntryID", err)
	}

	gotSource, err := store.Account(ctx, sourceID)
	if err != nil {
		t.Fatal(err)
	}
	gotDestination, err := store.Account(ctx, destinationID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSource.Balance.Amount() != 700 || gotDestination.Balance.Amount() != 500 {
		t.Fatalf("balances after posting = source:%d destination:%d, want 700 and 500",
			gotSource.Balance.Amount(), gotDestination.Balance.Amount())
	}

	tooLarge, err := money.New(701, money.SEK)
	if err != nil {
		t.Fatal(err)
	}
	failedEntry, err := domain.NewJournalEntry(prefix+"-insufficient-funds", time.Now().UTC(), []domain.Posting{
		{AccountID: sourceID, Direction: domain.Debit, Value: tooLarge},
		{AccountID: destinationID, Direction: domain.Credit, Value: tooLarge},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PostEntry(ctx, failedEntry); !errors.Is(err, account.ErrInsufficientFund) {
		t.Fatalf("failed post error = %v, want ErrInsufficientFund", err)
	}

	gotSource, err = store.Account(ctx, sourceID)
	if err != nil {
		t.Fatal(err)
	}
	gotDestination, err = store.Account(ctx, destinationID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSource.Balance.Amount() != 700 || gotDestination.Balance.Amount() != 500 {
		t.Fatalf("balances changed after rollback: source:%d destination:%d",
			gotSource.Balance.Amount(), gotDestination.Balance.Amount())
	}

	var failedEntryCount int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM journal_entries WHERE id = $1", failedEntry.ID).Scan(&failedEntryCount); err != nil {
		t.Fatal(err)
	}
	if failedEntryCount != 0 {
		t.Fatalf("failed journal entry persisted %d rows, want 0", failedEntryCount)
	}
}
