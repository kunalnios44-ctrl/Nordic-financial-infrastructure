package ledger_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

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

	db, err := sql.Open("pgx", dsn)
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
	// Concurrent requests with the same journal ID must have exactly one
	// winner. All losing requests must observe the durable duplicate boundary.
	duplicateAmount, err := money.New(50, money.SEK)
	if err != nil {
		t.Fatal(err)
	}
	duplicateEntry, err := domain.NewJournalEntry(prefix+"-concurrent-duplicate", time.Now().UTC(), []domain.Posting{
		{AccountID: sourceID, Direction: domain.Debit, Value: duplicateAmount},
		{AccountID: destinationID, Direction: domain.Credit, Value: duplicateAmount},
	})
	if err != nil {
		t.Fatal(err)
	}

	const duplicateWorkers = 12
	start := make(chan struct{})
	errs := make(chan error, duplicateWorkers)
	var workers sync.WaitGroup
	for i := 0; i < duplicateWorkers; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			errs <- store.PostEntry(ctx, duplicateEntry)
		}()
	}
	close(start)
	workers.Wait()
	close(errs)

	successes, duplicates := 0, 0
	for postErr := range errs {
		switch {
		case postErr == nil:
			successes++
		case errors.Is(postErr, ledger.ErrDuplicateEntryID):
			duplicates++
		default:
			t.Errorf("concurrent duplicate post returned unexpected error: %v", postErr)
		}
	}
	if successes != 1 || duplicates != duplicateWorkers-1 {
		t.Fatalf("concurrent duplicate results: successes=%d duplicates=%d, want 1 and %d",
			successes, duplicates, duplicateWorkers-1)
	}

	// Distinct concurrent transfers against the same accounts must not lose
	// balance updates. Sorted row locking plus serializable retries protects
	// the final balances.
	const transferWorkers = 8
	transferAmount, err := money.New(10, money.SEK)
	if err != nil {
		t.Fatal(err)
	}
	start = make(chan struct{})
	errs = make(chan error, transferWorkers)
	for i := 0; i < transferWorkers; i++ {
		workers.Add(1)
		entry, entryErr := domain.NewJournalEntry(fmt.Sprintf("%s-concurrent-%d", prefix, i), time.Now().UTC(), []domain.Posting{
			{AccountID: sourceID, Direction: domain.Debit, Value: transferAmount},
			{AccountID: destinationID, Direction: domain.Credit, Value: transferAmount},
		})
		if entryErr != nil {
			t.Fatal(entryErr)
		}
		go func(entry domain.JournalEntry) {
			defer workers.Done()
			<-start
			errs <- store.PostEntry(ctx, entry)
		}(entry)
	}
	close(start)
	workers.Wait()
	close(errs)
	for postErr := range errs {
		if postErr != nil {
			t.Errorf("concurrent distinct transfer failed: %v", postErr)
		}
	}

	gotSource, err = store.Account(ctx, sourceID)
	if err != nil {
		t.Fatal(err)
	}
	gotDestination, err = store.Account(ctx, destinationID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSource.Balance.Amount() != 570 || gotDestination.Balance.Amount() != 630 {
		t.Fatalf("balances after concurrent transfers = source:%d destination:%d, want 570 and 630",
			gotSource.Balance.Amount(), gotDestination.Balance.Amount())
	}

}


// TestPostgresStoreSurvivesDatabaseConnectionRestart verifies that account
// balances and journal records are read back from PostgreSQL through a fresh
// database connection, rather than relying on process-local state.
func TestPostgresStoreSurvivesDatabaseConnectionRestart(t *testing.T) {
	db := openPostgresIntegrationDB(t)
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	store, err := ledger.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}

	prefix := fmt.Sprintf("restart-it-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix+"-source", prefix+"-destination"
	source, err := account.New(sourceID, money.SEK, 1000)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := account.New(destinationID, money.SEK, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RegisterAccount(ctx, source); err != nil {
		t.Fatalf("register source account: %v", err)
	}
	if err := store.RegisterAccount(ctx, destination); err != nil {
		t.Fatalf("register destination account: %v", err)
	}

	amount, err := money.New(125, money.SEK)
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
		t.Fatalf("post entry before reconnect: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close original database connection: %v", err)
	}

	reopenedDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open fresh PostgreSQL connection: %v", err)
	}
	t.Cleanup(func() {
		_, _ = reopenedDB.ExecContext(context.Background(),
			"DELETE FROM journal_entries WHERE id = $1", entry.ID)
		_, _ = reopenedDB.ExecContext(context.Background(),
			"DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
		_ = reopenedDB.Close()
	})
	if err := reopenedDB.PingContext(ctx); err != nil {
		t.Fatalf("ping fresh PostgreSQL connection: %v", err)
	}

	reopenedStore, err := ledger.NewPostgresStore(reopenedDB)
	if err != nil {
		t.Fatal(err)
	}
	gotSource, err := reopenedStore.Account(ctx, sourceID)
	if err != nil {
		t.Fatalf("read source account after reconnect: %v", err)
	}
	gotDestination, err := reopenedStore.Account(ctx, destinationID)
	if err != nil {
		t.Fatalf("read destination account after reconnect: %v", err)
	}
	if gotSource.Balance.Amount() != 875 || gotDestination.Balance.Amount() != 125 {
		t.Fatalf("balances after reconnect = source:%d destination:%d, want 875 and 125",
			gotSource.Balance.Amount(), gotDestination.Balance.Amount())
	}

	var entryCount, lineCount int
	if err := reopenedDB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM journal_entries WHERE id = $1", entry.ID,
	).Scan(&entryCount); err != nil {
		t.Fatalf("read journal entry after reconnect: %v", err)
	}
	if err := reopenedDB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM journal_lines WHERE entry_id = $1", entry.ID,
	).Scan(&lineCount); err != nil {
		t.Fatalf("read journal lines after reconnect: %v", err)
	}
	if entryCount != 1 || lineCount != 2 {
		t.Fatalf("persisted journal records after reconnect = entries:%d lines:%d, want 1 and 2",
			entryCount, lineCount)
	}
}
