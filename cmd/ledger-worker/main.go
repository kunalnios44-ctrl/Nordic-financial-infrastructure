package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func runWorker(ctx context.Context, interval time.Duration, tick func(time.Time)) error {
	if interval <= 0 {
		interval = time.Second
	}
	if tick != nil {
		tick(time.Now().UTC())
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			if tick != nil {
				tick(now.UTC())
			}
		}
	}
}

func main() {
	interval := 5 * time.Second
	if raw := os.Getenv("LEDGER_WORKER_INTERVAL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			interval = parsed
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("ledger-worker started with interval=%s", interval)
	if err := runWorker(ctx, interval, func(now time.Time) {
		log.Printf("ledger-worker tick at %s", now.Format(time.RFC3339))
	}); err != nil {
		log.Fatalf("ledger-worker failed: %v", err)
	}
	log.Printf("ledger-worker stopped cleanly")
}
