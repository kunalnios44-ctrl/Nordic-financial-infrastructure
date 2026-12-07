package audit_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/audit"
)

func TestTrail_RecordAndQuery(t *testing.T) {
	trail := audit.NewTrail()
	now := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)

	if err := trail.Record(audit.Entry{
		ID:         "aud-001",
		Actor:      "system:ledger",
		Action:     "POST_JOURNAL",
		Resource:   "ledger:entry-100",
		OccurredAt: now,
	}); err != nil {
		t.Fatalf("expected record success, got %v", err)
	}

	if err := trail.Record(audit.Entry{
		ID:         "aud-002",
		Actor:      "service:payment",
		Action:     "APPROVE_PAYMENT",
		Resource:   "payment:pay-200",
		Outcome:    "APPROVED",
		OccurredAt: now.Add(time.Minute),
	}); err != nil {
		t.Fatalf("expected second record success, got %v", err)
	}

	byRes := trail.ListByResource("ledger:entry-100")
	if len(byRes) != 1 || byRes[0].ID != "aud-001" || byRes[0].Outcome != "SUCCESS" {
		t.Fatalf("unexpected ListByResource result: %+v", byRes)
	}

	all := trail.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(all))
	}
	all[0].Actor = "tampered"
	if trail.All()[0].Actor != "system:ledger" {
		t.Fatalf("expected All() to return an immutable copy")
	}
}

func TestTrail_ValidationAndDuplicate(t *testing.T) {
	trail := audit.NewTrail()
	now := time.Date(2026, 12, 7, 18, 5, 0, 0, time.UTC)

	base := audit.Entry{
		ID:         "aud-dup",
		Actor:      "system:compliance",
		Action:     "SCREEN_CUSTOMER",
		Resource:   "customer:cust-1",
		OccurredAt: now,
	}

	if err := trail.Record(base); err != nil {
		t.Fatalf("expected initial record success, got %v", err)
	}
	if err := trail.Record(base); !errors.Is(err, audit.ErrDuplicateEntry) {
		t.Fatalf("expected ErrDuplicateEntry, got %v", err)
	}

	if err := trail.Record(audit.Entry{Actor: "a", Action: "b", Resource: "c", OccurredAt: now}); !errors.Is(err, audit.ErrMissingID) {
		t.Fatalf("expected ErrMissingID, got %v", err)
	}
	if err := trail.Record(audit.Entry{ID: "1", Action: "b", Resource: "c", OccurredAt: now}); !errors.Is(err, audit.ErrMissingActor) {
		t.Fatalf("expected ErrMissingActor, got %v", err)
	}
	if err := trail.Record(audit.Entry{ID: "1", Actor: "a", Resource: "c", OccurredAt: now}); !errors.Is(err, audit.ErrMissingAction) {
		t.Fatalf("expected ErrMissingAction, got %v", err)
	}
	if err := trail.Record(audit.Entry{ID: "1", Actor: "a", Action: "b", OccurredAt: now}); !errors.Is(err, audit.ErrMissingResource) {
		t.Fatalf("expected ErrMissingResource, got %v", err)
	}
	if err := trail.Record(audit.Entry{ID: "1", Actor: "a", Action: "b", Resource: "c"}); !errors.Is(err, audit.ErrZeroTimestamp) {
		t.Fatalf("expected ErrZeroTimestamp, got %v", err)
	}
}
