package payment_test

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

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/payment"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
)

func openPaymentPostgres(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set; skipping PostgreSQL payment integration test")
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
	db := openPaymentPostgres(t)
	store, err := payment.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	prefix := fmt.Sprintf("payment-it-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM payments WHERE id LIKE $1", prefix+"-%")
	})

	created, err := payment.New(prefix+"-settle", "tx-settle", 12500, "DKK", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, created); err != nil {
		t.Fatalf("create payment: %v", err)
	}
	if err := store.Create(ctx, created); !errors.Is(err, payment.ErrDuplicatePaymentID) {
		t.Fatalf("duplicate create error = %v, want ErrDuplicatePaymentID", err)
	}
	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != payment.StatusInitiated || got.AmountMinor != created.AmountMinor || got.Currency != "DKK" {
		t.Fatalf("unexpected persisted payment: %+v", got)
	}
	if err := store.Settle(ctx, created.ID); err != nil {
		t.Fatalf("settle payment: %v", err)
	}
	if err := store.Reject(ctx, created.ID, "late rejection"); !errors.Is(err, payment.ErrPaymentFinalized) {
		t.Fatalf("reject settled payment error = %v, want ErrPaymentFinalized", err)
	}
	got, err = store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != payment.StatusSettled || got.SettledAt == nil {
		t.Fatalf("settled state was not durable: %+v", got)
	}

	rejected, err := payment.New(prefix+"-reject", "tx-reject", 4500, "CHF", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, rejected); err != nil {
		t.Fatal(err)
	}
	if err := store.Reject(ctx, rejected.ID, "compliance hold"); err != nil {
		t.Fatalf("reject payment: %v", err)
	}
	got, err = store.Get(ctx, rejected.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != payment.StatusRejected || got.RejectReason != "compliance hold" {
		t.Fatalf("rejected state was not durable: %+v", got)
	}

	concurrent, err := payment.New(prefix+"-concurrent", "tx-concurrent", 900, "SEK", time.Now().UTC())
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
			errs <- store.Settle(ctx, concurrent.ID)
		}()
	}
	close(start)
	workers.Wait()
	close(errs)

	successes, finalized := 0, 0
	for settleErr := range errs {
		switch {
		case settleErr == nil:
			successes++
		case errors.Is(settleErr, payment.ErrPaymentFinalized):
			finalized++
		default:
			t.Errorf("concurrent settle returned unexpected error: %v", settleErr)
		}
	}
	if successes != 1 || finalized != workersCount-1 {
		t.Fatalf("concurrent settle results: successes=%d finalized=%d, want 1 and %d",
			successes, finalized, workersCount-1)
	}

	if err := store.Settle(ctx, prefix+"-missing"); !errors.Is(err, payment.ErrPaymentNotFound) {
		t.Fatalf("missing payment settle error = %v, want ErrPaymentNotFound", err)
	}
}
