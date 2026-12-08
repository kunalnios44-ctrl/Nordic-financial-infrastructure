package observability_test

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/observability"
)

func TestMetrics_IncAndValueConcurrent(t *testing.T) {
	m := observability.NewMetrics()
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Inc("ledger_posts_total", 1)
		}()
	}
	wg.Wait()

	if got := m.Value("ledger_posts_total"); got != 20 {
		t.Fatalf("expected 20, got %d", got)
	}
}

func TestLogger_LogJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := observability.NewLogger("banking-api", &buf)
	at := time.Date(2026, 12, 8, 5, 30, 0, 0, time.UTC)

	err := logger.Log(at, "info", "payment accepted", map[string]string{
		"currency": "SEK",
	})
	if err != nil {
		t.Fatalf("expected log success, got %v", err)
	}

	var entry observability.LogEntry
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("expected valid json log entry, got %v", err)
	}
	if entry.Service != "banking-api" || entry.Level != "INFO" || entry.Message != "payment accepted" {
		t.Fatalf("unexpected log entry: %+v", entry)
	}
	if entry.Fields["currency"] != "SEK" {
		t.Fatalf("expected currency=SEK field, got %+v", entry.Fields)
	}
}
