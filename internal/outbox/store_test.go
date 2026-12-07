package outbox_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/outbox"
)

func TestOutboxStore_EnqueuePendingAndPublish(t *testing.T) {
	store := outbox.NewStore()
	created := time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)
	publishedAt := time.Date(2026, 12, 7, 17, 1, 0, 0, time.UTC)

	ev1, err := store.Enqueue("evt-01", "payment.settled", `{"id":"pay-01"}`, created)
	if err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if ev1.Status != outbox.StatusPending {
		t.Fatalf("expected StatusPending, got %q", ev1.Status)
	}

	// Duplicate ID should return existing event idempotently.
	ev1Dup, err := store.Enqueue("evt-01", "payment.settled", `{"id":"different"}`, created)
	if err != nil {
		t.Fatalf("unexpected duplicate enqueue error: %v", err)
	}
	if ev1Dup.Payload != ev1.Payload {
		t.Fatalf("expected idempotent existing payload %q, got %q", ev1.Payload, ev1Dup.Payload)
	}

	if _, err := store.Enqueue("evt-02", "settlement.recorded", `{"id":"stl-01"}`, created); err != nil {
		t.Fatalf("unexpected second enqueue error: %v", err)
	}

	pending := store.Pending()
	if len(pending) != 2 || pending[0].ID != "evt-01" || pending[1].ID != "evt-02" {
		t.Fatalf("unexpected pending events: %+v", pending)
	}

	if err := store.MarkPublished("evt-01", publishedAt); err != nil {
		t.Fatalf("unexpected MarkPublished error: %v", err)
	}

	pendingAfter := store.Pending()
	if len(pendingAfter) != 1 || pendingAfter[0].ID != "evt-02" {
		t.Fatalf("expected only evt-02 pending after publishing evt-01, got %+v", pendingAfter)
	}
}

func TestOutboxStore_ValidationErrors(t *testing.T) {
	store := outbox.NewStore()
	now := time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)

	if _, err := store.Enqueue("", "topic", "{}", now); !errors.Is(err, outbox.ErrEmptyEventID) {
		t.Fatalf("expected ErrEmptyEventID, got %v", err)
	}
	if _, err := store.Enqueue("evt-err", "", "{}", now); !errors.Is(err, outbox.ErrEmptyTopic) {
		t.Fatalf("expected ErrEmptyTopic, got %v", err)
	}
	if _, err := store.Enqueue("evt-err", "topic", "   ", now); !errors.Is(err, outbox.ErrEmptyPayload) {
		t.Fatalf("expected ErrEmptyPayload, got %v", err)
	}
	if err := store.MarkPublished("missing-evt", now); !errors.Is(err, outbox.ErrEventNotFound) {
		t.Fatalf("expected ErrEventNotFound, got %v", err)
	}
}
