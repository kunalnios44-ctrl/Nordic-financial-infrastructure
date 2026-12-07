package ledger

import (
	"strings"
	"sync"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/clock"
)

// AuditEvent represents an immutable record of an action performed by the ledger.
type AuditEvent struct {
	RecordedAt time.Time
	Action     string
	Reference  string
	Detail     string
}

// AuditLog stores ledger audit events safely for concurrent use.
type AuditLog struct {
	mu     sync.RWMutex
	clk    clock.Clock
	events []AuditEvent
}

// NewAuditLog creates an audit log. A nil clock defaults to the system clock.
func NewAuditLog(clk clock.Clock) *AuditLog {
	if clk == nil {
		clk = clock.SystemClock{}
	}

	return &AuditLog{
		clk:    clk,
		events: make([]AuditEvent, 0),
	}
}

// Record appends an event and returns the recorded value.
func (l *AuditLog) Record(action, reference, detail string) AuditEvent {
	ev := AuditEvent{
		RecordedAt: l.clk.Now().UTC(),
		Action:     strings.TrimSpace(action),
		Reference:  strings.TrimSpace(reference),
		Detail:     strings.TrimSpace(detail),
	}

	l.mu.Lock()
	l.events = append(l.events, ev)
	l.mu.Unlock()

	return ev
}

// Events returns a snapshot of all recorded events.
func (l *AuditLog) Events() []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()

	copied := make([]AuditEvent, len(l.events))
	copy(copied, l.events)
	return copied
}
