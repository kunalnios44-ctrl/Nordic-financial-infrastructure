package transaction_test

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

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/transaction"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
)

func openTransactionPostgres(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set; skipping PostgreSQL transaction integration test")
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
	db := openTransactionPostgres(t)
	store, err := transaction.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	prefix := fmt.Sprintf("transaction-it-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE id LIKE $1", prefix+"-%")
	})

	amount, err := money.New(25000, money.SEK)
	if err != nil {
		t.Fatal(err)
	}
	created, err := transaction.New(prefix+"-complete", "acct-source", "acct-target", amount, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, created); err != nil {
		t.Fatalf("create transaction: %v", err)
	}
	if err := store.Create(ctx, created); !errors.Is(err, transaction.ErrDuplicateID) {
		t.Fatalf("duplicate create error = %v, want ErrDuplicateID", err)
	}
	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != transaction.StatusPending || got.Amount.Amount() != 25000 || got.Amount.Currency() != money.SEK {
		t.Fatalf("unexpected persisted transaction: %+v", got)
	}
	if err := store.Complete(ctx, created.ID); err != nil {
		t.Fatalf("complete transaction: %v", err)
	}
	if err := store.Fail(ctx, created.ID); !errors.Is(err, transaction.ErrFinalStatus) {
		t.Fatalf("fail completed transaction error = %v, want ErrFinalStatus", err)
	}
	got, err = store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != transaction.StatusCompleted {
		t.Fatalf("completed state was not durable: %+v", got)
	}

	failed, err := transaction.New(prefix+"-fail", "acct-source", "acct-other", amount, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, failed); err != nil {
		t.Fatal(err)
	}
	if err := store.Fail(ctx, failed.ID); err != nil {
		t.Fatalf("fail transaction: %v", err)
	}
	got, err = store.Get(ctx, failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != transaction.StatusFailed {
		t.Fatalf("failed state was not durable: %+v", got)
	}

	concurrent, err := transaction.New(prefix+"-concurrent", "acct-source", "acct-concurrent", amount, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, concurrent); err != nil {
		t.Fatal(err)
	}
	const workersCount = 12
	start := make(chan struct{})
	errs := make(chan error, workersCount)
	var workers sync.WaitGroup
	for i := 0; i < workersCount; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			errs <- store.Complete(ctx, concurrent.ID)
		}()
	}
	close(start)
	workers.Wait()
	close(errs)

	successes, finalized := 0, 0
	for completeErr := range errs {
		switch {
		case completeErr == nil:
			successes++
		case errors.Is(completeErr, transaction.ErrFinalStatus):
			finalized++
		default:
			t.Errorf("concurrent complete returned unexpected error: %v", completeErr)
		}
	}
	if successes != 1 || finalized != workersCount-1 {
		t.Fatalf("concurrent complete results: successes=%d finalized=%d, want 1 and %d",
			successes, finalized, workersCount-1)
	}
	if err := store.Complete(ctx, prefix+"-missing"); !errors.Is(err, transaction.ErrTransactionNotFound) {
		t.Fatalf("missing transaction complete error = %v, want ErrTransactionNotFound", err)
	}
}
