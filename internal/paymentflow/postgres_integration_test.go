package paymentflow_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/paymentflow"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func openPaymentFlowDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set; skipping payment flow PostgreSQL integration test")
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
		t.Fatalf("apply migrations: %v", err)
	}
	return db
}

func TestTransferCommitsAllRecordsAndRejectsReplay(t *testing.T) {
	db := openPaymentFlowDB(t)
	store, err := paymentflow.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	prefix := fmt.Sprintf("payment-flow-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix + "-source", prefix + "-destination"
	source, err := account.New(sourceID, money.SEK, 5000)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := account.New(destinationID, money.SEK, 250)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO accounts (id, currency, status, balance_minor)
		VALUES ($1, $2, $3, $4), ($5, $6, $7, $8)`,
		source.ID, string(source.Currency), string(source.Status), source.Balance.Amount(),
		destination.ID, string(destination.Currency), string(destination.Status), destination.Balance.Amount())
	if err != nil {
		t.Fatalf("insert test accounts: %v", err)
	}
	request := paymentflow.Request{
		PaymentID: prefix + "-payment", TransactionID: prefix + "-transaction",
		JournalEntryID: prefix + "-journal", OutboxEventID: prefix + "-event",
		FromAccountID: sourceID, ToAccountID: destinationID,
		AmountMinor: 1250, Currency: money.SEK, CreatedAt: time.Now().UTC(),
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM outbox_events WHERE id = $1", request.OutboxEventID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM journal_entries WHERE id = $1", request.JournalEntryID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM payments WHERE id = $1", request.PaymentID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE id = $1", request.TransactionID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
	})

	if err := store.Transfer(ctx, request); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if err := store.Transfer(ctx, request); err == nil {
		t.Fatal("replayed transfer succeeded; want a duplicate-key error")
	}

	var sourceBalance, destinationBalance int64
	if err := db.QueryRowContext(ctx, "SELECT balance_minor FROM accounts WHERE id = $1", sourceID).Scan(&sourceBalance); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT balance_minor FROM accounts WHERE id = $1", destinationID).Scan(&destinationBalance); err != nil {
		t.Fatal(err)
	}
	if sourceBalance != 3750 || destinationBalance != 1500 {
		t.Fatalf("balances = %d and %d, want 3750 and 1500", sourceBalance, destinationBalance)
	}

	var paymentStatus, transactionStatus string
	if err := db.QueryRowContext(ctx, "SELECT status FROM payments WHERE id = $1", request.PaymentID).Scan(&paymentStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT status FROM transactions WHERE id = $1", request.TransactionID).Scan(&transactionStatus); err != nil {
		t.Fatal(err)
	}
	if paymentStatus != "SETTLED" || transactionStatus != "COMPLETED" {
		t.Fatalf("statuses = %s and %s, want SETTLED and COMPLETED", paymentStatus, transactionStatus)
	}

	var journalLines, events int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM journal_lines WHERE entry_id = $1", request.JournalEntryID).Scan(&journalLines); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox_events WHERE id = $1", request.OutboxEventID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if journalLines != 2 || events != 1 {
		t.Fatalf("journal lines=%d outbox events=%d, want 2 and 1", journalLines, events)
	}
}

func TestTransferRollsBackWhenSourceHasInsufficientFunds(t *testing.T) {
	db := openPaymentFlowDB(t)
	store, err := paymentflow.NewPostgresStore(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	prefix := fmt.Sprintf("payment-flow-rollback-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix + "-source", prefix + "-destination"
	_, err = db.ExecContext(ctx, `INSERT INTO accounts (id, currency, status, balance_minor)
		VALUES ($1, 'SEK', 'ACTIVE', 100), ($2, 'SEK', 'ACTIVE', 0)`, sourceID, destinationID)
	if err != nil {
		t.Fatal(err)
	}
	request := paymentflow.Request{
		PaymentID: prefix + "-payment", TransactionID: prefix + "-transaction",
		JournalEntryID: prefix + "-journal", OutboxEventID: prefix + "-event",
		FromAccountID: sourceID, ToAccountID: destinationID,
		AmountMinor: 200, Currency: money.SEK, CreatedAt: time.Now().UTC(),
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM outbox_events WHERE id = $1", request.OutboxEventID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM journal_entries WHERE id = $1", request.JournalEntryID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM payments WHERE id = $1", request.PaymentID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE id = $1", request.TransactionID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
	})
	if err := store.Transfer(ctx, request); !errors.Is(err, account.ErrInsufficientFund) {
		t.Fatalf("transfer error = %v, want insufficient funds", err)
	}
	for _, query := range []string{
		"SELECT COUNT(*) FROM payments WHERE id = $1",
		"SELECT COUNT(*) FROM transactions WHERE id = $1",
		"SELECT COUNT(*) FROM journal_entries WHERE id = $1",
		"SELECT COUNT(*) FROM outbox_events WHERE id = $1",
	} {
		var count int
		var id string
		switch {
		case query == "SELECT COUNT(*) FROM payments WHERE id = $1":
			id = request.PaymentID
		case query == "SELECT COUNT(*) FROM transactions WHERE id = $1":
			id = request.TransactionID
		case query == "SELECT COUNT(*) FROM journal_entries WHERE id = $1":
			id = request.JournalEntryID
		default:
			id = request.OutboxEventID
		}
		if err := db.QueryRowContext(ctx, query, id).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("failed transfer left %d rows for query %q", count, query)
		}
	}
}
