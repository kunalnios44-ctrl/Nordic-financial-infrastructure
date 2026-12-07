package ledger_test

import (
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/clock"
)

func TestAuditLog_RecordAndImmutability(t *testing.T) {
	fixedTime := time.Date(2026, 12, 7, 15, 14, 0, 0, time.UTC)
	clk := clock.FixedClock{Current: fixedTime}
	log := ledger.NewAuditLog(clk)

	recorded := log.Record("ENTRY_POSTED", "tx-2026-01", "posted 5000 SEK")
	if !recorded.RecordedAt.Equal(fixedTime) {
		t.Fatalf("expected timestamp %v, got %v", fixedTime, recorded.RecordedAt)
	}
	if recorded.Action != "ENTRY_POSTED" || recorded.Reference != "tx-2026-01" {
		t.Fatalf("unexpected audit event fields: %+v", recorded)
	}

	events := log.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	events[0].Action = "MUTATED"

	freshEvents := log.Events()
	if freshEvents[0].Action != "ENTRY_POSTED" {
		t.Fatalf("expected immutable audit event, got %q", freshEvents[0].Action)
	}
}
