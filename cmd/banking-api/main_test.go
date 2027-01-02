package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
)

type integrationVerifier struct{}

func (integrationVerifier) Verify(_ context.Context, token string) (authorization.Principal, error) {
	if token != "integration-test-token" {
		return authorization.Principal{}, errors.New("invalid test token")
	}
	return authorization.Principal{SubjectID: "integration-test", Role: authorization.RoleSystem}, nil
}

func TestBankingAPIHTTPPostgresAndIdempotency(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("POSTGRES_TEST_DSN")
	}
	if dsn == "" {
		t.Skip("DATABASE_URL or POSTGRES_TEST_DSN is not set; skipping PostgreSQL-backed HTTP test")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	if err := postgresmigrations.Run(ctx, db); err != nil {
		t.Fatalf("apply PostgreSQL migrations: %v", err)
	}

	prefix := fmt.Sprintf("banking-http-%d", time.Now().UnixNano())
	sourceID, destinationID := prefix+"-source", prefix+"-destination"
	key := prefix + "-idempotency"
	paymentID, transactionID := prefix+"-payment", prefix+"-transaction"
	journalID, eventID := prefix+"-journal", prefix+"-event"

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM outbox_events WHERE id = $1", eventID)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM journal_entries WHERE id = $1", journalID)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM payments WHERE id = $1", paymentID)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM transactions WHERE id = $1", transactionID)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM idempotency_records WHERE idempotency_key = $1", key)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM accounts WHERE id IN ($1, $2)", sourceID, destinationID)
	})

	server := httptest.NewServer(newHandler(db, integrationVerifier{}))
	defer server.Close()

	doRequest := func(method, path, idempotencyKey, body string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, server.URL+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatalf("create %s %s request: %v", method, path, err)
		}
		req.Header.Set("Authorization", "Bearer integration-test-token")
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer response.Body.Close()
		responseBody, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("read %s %s response: %v", method, path, err)
		}
		return response, responseBody
	}

	for _, id := range []string{sourceID, destinationID} {
		body := fmt.Sprintf("{\"id\":%q,\"currency\":\"SEK\",\"initial_balance_minor\":5000}", id)
		response, responseBody := doRequest(http.MethodPost, "/v1/accounts", "", body)
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("POST /v1/accounts status=%d body=%s", response.StatusCode, responseBody)
		}
	}

	paymentBody := fmt.Sprintf(
		"{\"payment_id\":%q,\"transaction_id\":%q,\"journal_entry_id\":%q,\"outbox_event_id\":%q,\"from_account_id\":%q,\"to_account_id\":%q,\"amount_minor\":1250,\"currency\":\"SEK\"}",
		paymentID, transactionID, journalID, eventID, sourceID, destinationID,
	)

	first, firstBody := doRequest(http.MethodPost, "/v1/payments", key, paymentBody)
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first POST /v1/payments status=%d body=%s", first.StatusCode, firstBody)
	}

	replay, replayBody := doRequest(http.MethodPost, "/v1/payments", key, paymentBody)
	if replay.StatusCode != http.StatusOK {
		t.Fatalf("duplicate POST /v1/payments status=%d body=%s", replay.StatusCode, replayBody)
	}
	var firstResult, replayResult paymentResponse
	if err := json.Unmarshal(firstBody, &firstResult); err != nil {
		t.Fatalf("decode first payment response: %v", err)
	}
	if err := json.Unmarshal(replayBody, &replayResult); err != nil {
		t.Fatalf("decode replay payment response: %v", err)
	}
	if firstResult != replayResult {
		t.Fatalf("replayed payment result=%+v, want original result %+v", replayResult, firstResult)
	}

	changedBody := bytes.Replace([]byte(paymentBody), []byte("\"amount_minor\":1250"), []byte("\"amount_minor\":1251"), 1)
	conflict, conflictBody := doRequest(http.MethodPost, "/v1/payments", key, string(changedBody))
	if conflict.StatusCode != http.StatusConflict {
		t.Fatalf("changed request reusing Idempotency-Key status=%d body=%s, want 409", conflict.StatusCode, conflictBody)
	}

	readAccount := func(id string) accountResponse {
		t.Helper()
		response, responseBody := doRequest(http.MethodGet, "/v1/accounts/"+id, "", "")
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET /v1/accounts/%s status=%d body=%s", id, response.StatusCode, responseBody)
		}
		var result accountResponse
		if err := json.Unmarshal(responseBody, &result); err != nil {
			t.Fatalf("decode account %s response: %v", id, err)
		}
		return result
	}

	sender := readAccount(sourceID)
	receiver := readAccount(destinationID)
	if sender.BalanceMinor != 3750 {
		t.Errorf("sender balance_minor=%d, want 3750 (one 1250 debit from 5000)", sender.BalanceMinor)
	}
	if receiver.BalanceMinor != 6250 {
		t.Errorf("receiver balance_minor=%d, want 6250 (one 1250 credit to 5000)", receiver.BalanceMinor)
	}
	if sender.ID != sourceID || receiver.ID != destinationID {
		t.Fatalf("GET account IDs = %q and %q, want %q and %q", sender.ID, receiver.ID, sourceID, destinationID)
	}


	ledgerHTTP, ledgerBody := doRequest(http.MethodGet, "/v1/accounts/"+sourceID+"/ledger?limit=10", "", "")
	if ledgerHTTP.StatusCode != http.StatusOK { t.Fatalf("GET account ledger status=%d body=%s", ledgerHTTP.StatusCode, ledgerBody) }
	var ledgerResult ledgerResponse
	if err := json.Unmarshal(ledgerBody, &ledgerResult); err != nil { t.Fatalf("decode ledger response: %v", err) }
	if ledgerResult.AccountID != sourceID || len(ledgerResult.Entries) != 1 { t.Fatalf("ledger result=%+v, want one entry for %s", ledgerResult, sourceID) }
	entry := ledgerResult.Entries[0]
	if entry.EntryID != journalID || entry.Currency != "SEK" || entry.Side != "DEBIT" || entry.AmountMinor != 1250 { t.Fatalf("ledger entry=%+v, want %s SEK DEBIT 1250", entry, journalID) }
	if entry.PostedAt.IsZero() { t.Fatal("ledger entry posted_at is zero") }

	// Verify the HTTP payment request committed every related PostgreSQL record.
	var paymentStatus, transactionStatus string
	if err := db.QueryRowContext(ctx, "SELECT status FROM payments WHERE id = $1", paymentID).Scan(&paymentStatus); err != nil {
		t.Fatalf("read persisted payment status: %v", err)
	}
	if paymentStatus != "SETTLED" {
		t.Errorf("persisted payment status=%q, want SETTLED", paymentStatus)
	}
	if err := db.QueryRowContext(ctx, "SELECT status FROM transactions WHERE id = $1", transactionID).Scan(&transactionStatus); err != nil {
		t.Fatalf("read persisted transaction status: %v", err)
	}
	if transactionStatus != "COMPLETED" {
		t.Errorf("persisted transaction status=%q, want COMPLETED", transactionStatus)
	}

	var journalLines int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM journal_lines WHERE entry_id = $1", journalID).Scan(&journalLines); err != nil {
		t.Fatalf("count persisted journal lines: %v", err)
	}
	if journalLines != 2 {
		t.Errorf("persisted journal lines=%d, want 2", journalLines)
	}

	var outboxTopic, outboxStatus string
	if err := db.QueryRowContext(ctx, "SELECT topic, status FROM outbox_events WHERE id = $1", eventID).Scan(&outboxTopic, &outboxStatus); err != nil {
		t.Fatalf("read persisted outbox event: %v", err)
	}
	if outboxTopic == "" {
		t.Error("persisted outbox topic is empty")
	}
	if outboxStatus != "PENDING" {
		t.Errorf("persisted outbox status=%q, want PENDING", outboxStatus)
	}
}

func TestBankingAPIAuthenticationAndAuthorization(t *testing.T) {
	handler := newHandler(nil, integrationVerifier{})
	request := func(method, path, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		return recorder
	}
	if got := request(http.MethodPost, "/v1/accounts", "").Code; got != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d, want 401", got)
	}
	if got := request(http.MethodPost, "/v1/accounts", "bad-token").Code; got != http.StatusUnauthorized {
		t.Fatalf("invalid token status=%d, want 401", got)
	}
	if got := request(http.MethodPost, "/v1/accounts", "integration-test-token").Code; got != http.StatusBadRequest {
		t.Fatalf("system role should pass authorization and reach validation, status=%d, want 400", got)
	}
	if got := request(http.MethodGet, "/v1/accounts/demo", "integration-test-token").Code; got != http.StatusInternalServerError {
		t.Fatalf("authorized request should reach storage, status=%d, want 500", got)
	}
}
