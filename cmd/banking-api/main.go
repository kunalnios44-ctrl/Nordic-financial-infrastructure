package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authn"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/paymentflow"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

type TokenVerifier interface {
	Verify(context.Context, string) (authorization.Principal, error)
}

type healthResponse struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type accountRequest struct {
	ID                  string `json:"id"`
	Currency            string `json:"currency"`
	InitialBalanceMinor int64  `json:"initial_balance_minor"`
}

type accountResponse struct {
	ID           string `json:"id"`
	Currency     string `json:"currency"`
	Status       string `json:"status"`
	BalanceMinor int64  `json:"balance_minor"`
}

type ledgerEntryResponse struct {
 EntryID string `json:"entry_id"`
 Currency string `json:"currency"`
 PostedAt time.Time `json:"posted_at"`
 Side string `json:"side"`
 AmountMinor int64 `json:"amount_minor"`
}
type ledgerResponse struct { AccountID string `json:"account_id"`; Entries []ledgerEntryResponse `json:"entries"` }

type paymentRequest struct {
	PaymentID       string `json:"payment_id"`
	TransactionID   string `json:"transaction_id"`
	JournalEntryID  string `json:"journal_entry_id"`
	OutboxEventID   string `json:"outbox_event_id"`
	FromAccountID   string `json:"from_account_id"`
	ToAccountID     string `json:"to_account_id"`
	AmountMinor     int64  `json:"amount_minor"`
	Currency        string `json:"currency"`
}

type paymentResponse struct {
	PaymentID     string `json:"payment_id"`
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return false
	}
	return true
}

func newHandler(db *sql.DB, verifier TokenVerifier) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, healthResponse{Service: "banking-api", Status: "ok"})
	})
	mux.HandleFunc("/healthz", methodNotAllowed(http.MethodGet))
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/readyz", methodNotAllowed(http.MethodGet))

	mux.HandleFunc("POST /v1/accounts", func(w http.ResponseWriter, r *http.Request) {
		var request accountRequest
		if !decodeJSON(w, r, &request) {
			return
		}
		currency := money.Currency(strings.ToUpper(strings.TrimSpace(request.Currency)))
		created, err := account.New(request.ID, currency, request.InitialBalanceMinor)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		store, err := ledger.NewPostgresStore(db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "account persistence unavailable")
			return
		}
		if err := store.RegisterAccount(r.Context(), created); err != nil {
			if errors.Is(err, ledger.ErrDuplicateAccount) {
				writeError(w, http.StatusConflict, "account already exists")
				return
			}
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, accountResponse{
			ID: created.ID, Currency: string(created.Currency), Status: string(created.Status),
			BalanceMinor: created.Balance.Amount(),
		})
	})

	mux.HandleFunc("GET /v1/accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		store, err := ledger.NewPostgresStore(db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "account persistence unavailable")
			return
		}
		found, err := store.Account(r.Context(), r.PathValue("id"))
		if err != nil {
			if errors.Is(err, ledger.ErrAccountNotFound) {
				writeError(w, http.StatusNotFound, "account not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not read account")
			return
		}
		writeJSON(w, http.StatusOK, accountResponse{
			ID: found.ID, Currency: string(found.Currency), Status: string(found.Status),
			BalanceMinor: found.Balance.Amount(),
		})
	})


	mux.HandleFunc("GET /v1/accounts/{id}/ledger", func(w http.ResponseWriter, r *http.Request) {
		accountID := strings.TrimSpace(r.PathValue("id"))
		if accountID == "" { writeError(w, http.StatusBadRequest, "account id is required"); return }
		limit := 50
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > 100 { writeError(w, http.StatusBadRequest, "limit must be between 1 and 100"); return }
			limit = parsed
		}
		store, err := ledger.NewPostgresStore(db)
		if err != nil { writeError(w, http.StatusInternalServerError, "ledger persistence unavailable"); return }
		if _, err := store.Account(r.Context(), accountID); err != nil {
			if errors.Is(err, ledger.ErrAccountNotFound) { writeError(w, http.StatusNotFound, "account not found"); return }
			writeError(w, http.StatusInternalServerError, "could not read account"); return
		}
		rows, err := db.QueryContext(r.Context(), `SELECT je.id, je.currency, je.posted_at, jl.side, jl.amount_minor
			FROM journal_lines jl JOIN journal_entries je ON je.id = jl.entry_id
			WHERE jl.account_id = $1 ORDER BY je.posted_at DESC, je.id DESC, jl.id DESC LIMIT $2`, accountID, limit)
		if err != nil { writeError(w, http.StatusInternalServerError, "could not read ledger entries"); return }
		defer rows.Close()
		entries := make([]ledgerEntryResponse, 0)
		for rows.Next() {
			var entry ledgerEntryResponse
			if err := rows.Scan(&entry.EntryID, &entry.Currency, &entry.PostedAt, &entry.Side, &entry.AmountMinor); err != nil { writeError(w, http.StatusInternalServerError, "could not read ledger entries"); return }
			entry.PostedAt = entry.PostedAt.UTC()
			entries = append(entries, entry)
		}
		if err := rows.Err(); err != nil { writeError(w, http.StatusInternalServerError, "could not read ledger entries"); return }
		writeJSON(w, http.StatusOK, ledgerResponse{AccountID: accountID, Entries: entries})
	})

	mux.HandleFunc("POST /v1/payments", func(w http.ResponseWriter, r *http.Request) {
		var request paymentRequest
		if !decodeJSON(w, r, &request) {
			return
		}
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		if key == "" {
			writeError(w, http.StatusBadRequest, "Idempotency-Key header is required")
			return
		}
		body, err := json.Marshal(request)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid payment request")
			return
		}
		digest := sha256.Sum256(body)
		requestKey := hex.EncodeToString(digest[:])

		var storedKey, cached, state string
		err = db.QueryRowContext(r.Context(),
			"SELECT request_key, response, state FROM idempotency_records WHERE idempotency_key = $1", key,
		).Scan(&storedKey, &cached, &state)
		if err == nil {
			if storedKey != requestKey {
				writeError(w, http.StatusConflict, "Idempotency-Key was already used with a different request")
				return
			}
			if state == "COMPLETED" {
				var response paymentResponse
				if json.Unmarshal([]byte(cached), &response) != nil {
					writeError(w, http.StatusInternalServerError, "stored idempotency response is invalid")
					return
				}
				writeJSON(w, http.StatusOK, response)
				return
			}
			var paymentStatus string
			lookupErr := db.QueryRowContext(r.Context(),
				"SELECT status FROM payments WHERE id = $1", request.PaymentID,
			).Scan(&paymentStatus)
			if lookupErr == nil && paymentStatus == "SETTLED" {
				response := paymentResponse{PaymentID: request.PaymentID, TransactionID: request.TransactionID, Status: "SETTLED"}
				encoded, _ := json.Marshal(response)
				if _, updateErr := db.ExecContext(r.Context(),
					"UPDATE idempotency_records SET response = $1, state = 'COMPLETED', updated_at = NOW() WHERE idempotency_key = $2",
					string(encoded), key,
				); updateErr != nil {
					writeError(w, http.StatusInternalServerError, "could not finalize idempotency response")
					return
				}
				writeJSON(w, http.StatusOK, response)
				return
			}
			writeError(w, http.StatusConflict, "request with this Idempotency-Key is still in progress")
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusInternalServerError, "idempotency store unavailable")
			return
		}
		if _, err := db.ExecContext(r.Context(),
			"INSERT INTO idempotency_records (idempotency_key, request_key, state) VALUES ($1, $2, 'IN_PROGRESS')",
			key, requestKey,
		); err != nil {
			writeError(w, http.StatusConflict, "request with this Idempotency-Key is already being processed")
			return
		}

		store, err := paymentflow.NewPostgresStore(db)
		if err != nil {
			_, _ = db.ExecContext(r.Context(), "DELETE FROM idempotency_records WHERE idempotency_key = $1 AND state = 'IN_PROGRESS'", key)
			writeError(w, http.StatusInternalServerError, "payment persistence unavailable")
			return
		}
		err = store.Transfer(r.Context(), paymentflow.Request{
			PaymentID: request.PaymentID, TransactionID: request.TransactionID,
			JournalEntryID: request.JournalEntryID, OutboxEventID: request.OutboxEventID,
			FromAccountID: request.FromAccountID, ToAccountID: request.ToAccountID,
			AmountMinor: request.AmountMinor, Currency: money.Currency(strings.ToUpper(strings.TrimSpace(request.Currency))),
		})
		if err != nil {
			_, _ = db.ExecContext(r.Context(), "DELETE FROM idempotency_records WHERE idempotency_key = $1 AND state = 'IN_PROGRESS'", key)
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response := paymentResponse{PaymentID: request.PaymentID, TransactionID: request.TransactionID, Status: "SETTLED"}
		encoded, err := json.Marshal(response)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not encode payment response")
			return
		}
		if _, err := db.ExecContext(r.Context(),
			"UPDATE idempotency_records SET response = $1, state = 'COMPLETED', updated_at = NOW() WHERE idempotency_key = $2 AND request_key = $3 AND state = 'IN_PROGRESS'",
			string(encoded), key, requestKey,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "could not finalize idempotency response")
			return
		}
		writeJSON(w, http.StatusCreated, response)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var permission authorization.Permission
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/accounts":
			permission = authorization.PermAccountWrite
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/accounts/"):
			permission = authorization.PermAccountRead
		case r.Method == http.MethodPost && r.URL.Path == "/v1/payments":
			permission = authorization.PermPaymentApprove
		default:
			mux.ServeHTTP(w, r)
			return
		}
		if verifier == nil {
			writeError(w, http.StatusServiceUnavailable, "authentication is not configured")
			return
		}
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) || strings.TrimSpace(strings.TrimPrefix(header, prefix)) == "" {
			writeError(w, http.StatusUnauthorized, "bearer token is required")
			return
		}
		principal, err := verifier.Verify(r.Context(), strings.TrimSpace(strings.TrimPrefix(header, prefix)))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid bearer token")
			return
		}
		if err := authorization.Authorize(principal, permission); err != nil {
			writeError(w, http.StatusForbidden, "permission denied")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func methodNotAllowed(allowed string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allowed)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func run(ctx context.Context, addr, databaseURL, issuer, audience, jwksURL string) error {
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	verifier, err := authn.NewVerifier(authn.Config{Issuer: issuer, Audience: audience, JWKSURL: jwksURL})
	if err != nil {
		return fmt.Errorf("configure JWT verification: %w", err)
	}
	if err := verifier.Warmup(ctx); err != nil {
		return fmt.Errorf("load JWT signing keys: %w", err)
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open PostgreSQL connection: %w", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	startupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(startupCtx); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if err := postgresmigrations.Run(startupCtx, db); err != nil {
		return fmt.Errorf("run PostgreSQL migrations: %w", err)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           newHandler(db, verifier),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		return srv.Shutdown(shutCtx)
	case err := <-errCh:
		return err
	}
}

func main() {
	addr := ":8080"
	if value := os.Getenv("BANKING_API_ADDR"); value != "" {
		addr = value
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, addr, os.Getenv("DATABASE_URL"), os.Getenv("JWT_ISSUER"), os.Getenv("JWT_AUDIENCE"), os.Getenv("JWT_JWKS_URL")); err != nil {
		log.Fatalf("banking-api stopped with error: %v", err)
	}
}
