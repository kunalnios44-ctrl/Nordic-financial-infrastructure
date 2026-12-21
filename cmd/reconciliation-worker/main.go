package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const reconciliationQuery = `
SELECT COUNT(*) AS account_count,
       COUNT(*) FILTER (WHERE a.balance_minor <> a.opening_balance_minor + COALESCE(j.net_balance_minor, 0)) AS mismatch_count,
       COALESCE(SUM(a.balance_minor - a.opening_balance_minor - COALESCE(j.net_balance_minor, 0)), 0) AS net_difference_minor
FROM accounts a
LEFT JOIN (
    SELECT account_id,
           SUM(CASE side WHEN 'CREDIT' THEN amount_minor WHEN 'DEBIT' THEN -amount_minor END) AS net_balance_minor
    FROM journal_lines
    GROUP BY account_id
) j ON j.account_id = a.id
`

func reconcile(ctx context.Context, db *sql.DB) error {
	var accounts, mismatches, difference int64
	if err := db.QueryRowContext(ctx, reconciliationQuery).Scan(&accounts, &mismatches, &difference); err != nil {
		return err
	}
	status := "OK"
	if mismatches != 0 {
		status = "FAILED"
	}
	log.Printf("reconciliation_summary accounts=%d mismatches=%d net_difference_minor=%d status=%s", accounts, mismatches, difference, status)
	return nil
}

func main() {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("open PostgreSQL: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(3)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		cancel()
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	cancel()
	interval := 30 * time.Second
	if raw := os.Getenv("RECONCILIATION_WORKER_INTERVAL"); raw != "" {
		parsed, parseErr := time.ParseDuration(raw)
		if parseErr != nil || parsed <= 0 {
			log.Fatalf("invalid RECONCILIATION_WORKER_INTERVAL %q", raw)
		}
		interval = parsed
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	log.Printf("reconciliation_worker_started interval=%s", interval)
	for {
		cycleCtx, cycleCancel := context.WithTimeout(ctx, 15*time.Second)
		if err := reconcile(cycleCtx, db); err != nil && ctx.Err() == nil {
			log.Printf("reconciliation_failed error=%q", err)
		}
		cycleCancel()
		select {
		case <-ctx.Done():
			log.Printf("reconciliation_worker_stopped")
			return
		case <-ticker.C:
		}
	}
}
