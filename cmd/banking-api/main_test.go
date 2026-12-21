package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
)

func TestBankingAPIHTTPPostgresAndIdempotency(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set; skipping PostgreSQL-backed HTTP test")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := postgresmigrations.Run(ctx, db); err != nil {
		t.Fatal(err)
	}

	prefix := fmt.Sprintf("banking-http-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix+"-source", prefix+"-destination"
	key := prefix + "-idempotency"
	paymentID, transactionID := prefix+"-payment", prefix+"-transaction"
	journalID, eventID := prefix+"-journal", prefix+"-event"
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM outbox_events WHERE id = $1", eventID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM journal_entries WHERE id = $1", journalID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM payments WHERE id = $1", paymentID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE id = $1", transactionID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM idempotency_records WHERE idempotency_key = $1", key)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
	})

	handler := newHandler(db)
	request := func(method, path, idempotencyKey, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if got := request(http.MethodGet, "/healthz", "", ""); got.Code != http.StatusOK {
		t.Fatalf("GET /healthz status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request(http.MethodGet, "/readyz", "", ""); got.Code != http.StatusNoContent {
		t.Fatalf("GET /readyz status=%d body=%s", got.Code, got.Body.String())
	}
	for _, id := range []string{sourceID, destinationID} {
		body := fmt.Sprintf(`{"id":%q,"currency":"SEK","initial_balance_minor":5000}`, id)
		if got := request(http.MethodPost, "/v1/accounts", "", body); got.Code != http.StatusCreated {
			t.Fatalf("POST /v1/accounts status=%d body=%s", got.Code, got.Body.String())
		}
	}
	if got := request(http.MethodGet, "/v1/accounts/"+sourceID, "", ""); got.Code != http.StatusOK {
		t.Fatalf("GET /v1/accounts/{id} status=%d body=%s", got.Code, got.Body.String())
	}

	paymentBody := fmt.Sprintf(`{"payment_id":%q,"transaction_id":%q,"journal_entry_id":%q,"outbox_event_id":%q,"from_account_id":%q,"to_account_id":%q,"amount_minor":1250,"currency":"SEK"}`,
		paymentID, transactionID, journalID, eventID, sourceID, destinationID)
	if got := request(http.MethodPost, "/v1/payments", "", paymentBody); got.Code != http.StatusBadRequest {
		t.Fatalf("payment without Idempotency-Key status=%d, want 400", got.Code)
	}
	first := request(http.MethodPost, "/v1/payments", key, paymentBody)
	if first.Code != http.StatusCreated {
		t.Fatalf("first payment status=%d body=%s", first.Code, first.Body.String())
	}
	replay := request(http.MethodPost, "/v1/payments", key, paymentBody)
	if replay.Code != http.StatusOK || replay.Body.String() == "" {
		t.Fatalf("payment replay status=%d body=%s", replay.Code, replay.Body.String())
	}
	changed := bytes.Replace([]byte(paymentBody), []byte("1250"), []byte("1251"), 1)
	if got := request(http.MethodPost, "/v1/payments", key, string(changed)); got.Code != http.StatusConflict {
		t.Fatalf("changed request reusing key status=%d, want 409", got.Code)
	}
	var settledCount int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM payments WHERE id = $1 AND status = 'SETTLED'", paymentID).Scan(&settledCount); err != nil {
		t.Fatal(err)
	}
	if settledCount != 1 {
		t.Fatalf("settled payment count=%d, want 1", settledCount)
	}
}
