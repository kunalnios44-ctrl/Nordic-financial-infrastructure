package audit

import (
	"errors"
	"strings"
	"sync"
	"time"
)

type Entry struct {
	ID         string
	Actor      string
	Action     string
	Resource   string
	Outcome    string
	OccurredAt time.Time
}

var (
	ErrMissingID       = errors.New("audit entry id is required")
	ErrMissingActor    = errors.New("audit actor is required")
	ErrMissingAction   = errors.New("audit action is required")
	ErrMissingResource = errors.New("audit resource is required")
	ErrZeroTimestamp   = errors.New("audit occurred_at timestamp is required")
	ErrDuplicateEntry  = errors.New("duplicate audit entry id")
)

type Trail struct {
	mu      sync.RWMutex
	entries []Entry
	seen    map[string]struct{}
}

// NewTrail creates an empty, concurrency-safe audit trail.
func NewTrail() *Trail {
	return &Trail{
		seen: make(map[string]struct{}),
	}
}

// Record validates and appends an entry. IDs are unique within a trail.
func (t *Trail) Record(e Entry) error {
	if t == nil {
		return errors.New("audit trail is nil")
	}

	e.ID = strings.TrimSpace(e.ID)
	e.Actor = strings.TrimSpace(e.Actor)
	e.Action = strings.TrimSpace(e.Action)
	e.Resource = strings.TrimSpace(e.Resource)
	e.Outcome = strings.TrimSpace(e.Outcome)

	switch {
	case e.ID == "":
		return ErrMissingID
	case e.Actor == "":
		return ErrMissingActor
	case e.Action == "":
		return ErrMissingAction
	case e.Resource == "":
		return ErrMissingResource
	case e.OccurredAt.IsZero():
		return ErrZeroTimestamp
	}

	if e.Outcome == "" {
		e.Outcome = "SUCCESS"
	}
	e.OccurredAt = e.OccurredAt.UTC()

	t.mu.Lock()
	defer t.mu.Unlock()

	// Keep the zero value of Trail usable as well as values from NewTrail.
	if t.seen == nil {
		t.seen = make(map[string]struct{})
	}
	if _, exists := t.seen[e.ID]; exists {
		return ErrDuplicateEntry
	}

	t.seen[e.ID] = struct{}{}
	t.entries = append(t.entries, e)
	return nil
}

// ListByResource returns a snapshot of entries matching resource.
func (t *Trail) ListByResource(resource string) []Entry {
	if t == nil {
		return nil
	}

	target := strings.TrimSpace(resource)

	t.mu.RLock()
	defer t.mu.RUnlock()

	var out []Entry
	for _, e := range t.entries {
		if e.Resource == target {
			out = append(out, e)
		}
	}
	return out
}

// All returns a snapshot of every recorded entry.
func (t *Trail) All() []Entry {
	if t == nil {
		return nil
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	out := make([]Entry, len(t.entries))
	copy(out, t.entries)
	return out
}
