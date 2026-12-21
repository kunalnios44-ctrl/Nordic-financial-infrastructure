package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/outbox"
)

const (
	defaultInterval = 5 * time.Second
	batchSize       = 100
	leaseDuration    = 30 * time.Second
)

func processEvent(payload string) error {
	var event any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(&event); err != nil {
		return fmt.Errorf("decode event payload: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, errors.New("EOF")) && err == nil {
		return errors.New("event payload contains trailing JSON values")
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("normalize event payload: %w", err)
	}
	log.Printf("outbox_event payload=%s", encoded)
	return nil
}

func runWorker(ctx context.Context, store *outbox.PostgresStore, worker string, interval time.Duration) error {
	if interval <= 0 {
		interval = defaultInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	process := func() {
		events, err := store.ClaimBatch(ctx, worker, batchSize, leaseDuration)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("outbox_claim_failed worker=%q error=%q", worker, err)
			}
			return
		}
		for _, event := range events {
			if err := processEvent(event.Payload); err != nil {
				log.Printf("outbox_event_failed id=%q topic=%q error=%q", event.ID, event.Topic, err)
				if retryErr := store.Retry(ctx, event.ID, worker, err.Error(), time.Now().UTC().Add(30*time.Second)); retryErr != nil {
					log.Printf("outbox_retry_failed id=%q error=%q", event.ID, retryErr)
				}
				continue
			}
			if err := store.MarkPublished(ctx, event.ID, worker, time.Now().UTC()); err != nil {
				log.Printf("outbox_publish_ack_failed id=%q error=%q", event.ID, err)
				if retryErr := store.Retry(ctx, event.ID, worker, err.Error(), time.Now().UTC().Add(30*time.Second)); retryErr != nil {
					log.Printf("outbox_retry_failed id=%q error=%q", event.ID, retryErr)
				}
				continue
			}
			log.Printf("outbox_event_published id=%q topic=%q", event.ID, event.Topic)
		}
		if len(events) > 0 {
			log.Printf("outbox_batch_completed worker=%q claimed=%d", worker, len(events))
		}
	}
	process()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			process()
		}
	}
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
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		cancel()
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	cancel()
	store, err := outbox.NewPostgresStore(db)
	if err != nil {
		log.Fatalf("create outbox store: %v", err)
	}
	worker, err := os.Hostname()
	if err != nil || strings.TrimSpace(worker) == "" {
		worker = "ledger-worker"
	}
	worker = fmt.Sprintf("%s-%d", worker, os.Getpid())
	interval := defaultInterval
	if raw := os.Getenv("LEDGER_WORKER_INTERVAL"); raw != "" {
		parsed, parseErr := time.ParseDuration(raw)
		if parseErr != nil || parsed <= 0 {
			log.Fatalf("invalid LEDGER_WORKER_INTERVAL %q", raw)
		}
		interval = parsed
	}
	log.Printf("ledger_worker_started worker=%q interval=%s", worker, interval)
	if err := runWorker(ctx, store, worker, interval); err != nil {
		log.Fatalf("ledger worker stopped with error: %v", err)
	}
	log.Printf("ledger_worker_stopped")
}
