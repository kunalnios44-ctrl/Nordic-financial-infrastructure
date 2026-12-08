package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func runReconciliationWorker(ctx context.Context, interval time.Duration, reconcileFn func(time.Time)) error {
	if interval <= 0 {
		interval = time.Second
	}
	if reconcileFn != nil {
		reconcileFn(time.Now().UTC())
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			if reconcileFn != nil {
				reconcileFn(now.UTC())
			}
		}
	}
}

func main() {
	interval := 10 * time.Second
	if raw := os.Getenv("RECONCILIATION_WORKER_INTERVAL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			interval = parsed
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("reconciliation-worker started with interval=%s", interval)
	if err := runReconciliationWorker(ctx, interval, func(now time.Time) {
		log.Printf("reconciliation-worker cycle at %s", now.Format(time.RFC3339))
	}); err != nil {
		log.Fatalf("reconciliation-worker failed: %v", err)
	}
	log.Printf("reconciliation-worker stopped cleanly")
}
