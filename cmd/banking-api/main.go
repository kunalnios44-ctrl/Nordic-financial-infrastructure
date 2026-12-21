package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/paymentflow"
	postgresmigrations "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/migrations/postgres"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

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

func newHandler(db *sql.DB) http.Handler {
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

	mux.HandleFunc("POST /v1/payments", func(w http.ResponseWriter, r *http.Request) {
		var request paymentRequest
		if !decodeJSON(w, r, &request) {
			return
		}
		store, err := paymentflow.NewPostgresStore(db)
		if err != nil {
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
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, paymentResponse{
			PaymentID: request.PaymentID, TransactionID: request.TransactionID, Status: "SETTLED",
		})
	})

	return mux
}

func methodNotAllowed(allowed string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allowed)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func run(ctx context.Context, addr, databaseURL string) error {
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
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
		Handler:           newHandler(db),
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
	if err := run(ctx, addr, os.Getenv("DATABASE_URL")); err != nil {
		log.Fatalf("banking-api stopped with error: %v", err)
	}
}
