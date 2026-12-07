package outbox

import (
	"errors"
	"strings"
	"sync"
	"time"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPublished Status = "PUBLISHED"
)

var (
	ErrEmptyEventID  = errors.New("outbox event id is required")
	ErrEmptyTopic    = errors.New("outbox event topic is required")
	ErrEmptyPayload  = errors.New("outbox event payload is required")
	ErrEventNotFound = errors.New("outbox event not found")
)

type Event struct {
	ID          string
	Topic       string
	Payload     string
	CreatedAt   time.Time
	PublishedAt *time.Time
	Status      Status
}

type Store struct {
	mu     sync.Mutex
	order  []string
	events map[string]Event
}

func NewStore() *Store {
	return &Store{
		order:  make([]string, 0),
		events: make(map[string]Event),
	}
}

func (s *Store) Enqueue(id, topic, payload string, createdAt time.Time) (Event, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Event{}, ErrEmptyEventID
	}
	trimmedTopic := strings.TrimSpace(topic)
	if trimmedTopic == "" {
		return Event{}, ErrEmptyTopic
	}
	if strings.TrimSpace(payload) == "" {
		return Event{}, ErrEmptyPayload
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.events[trimmedID]; ok {
		return existing, nil
	}

	ev := Event{
		ID:        trimmedID,
		Topic:     trimmedTopic,
		Payload:   payload,
		CreatedAt: createdAt.UTC(),
		Status:    StatusPending,
	}
	s.events[trimmedID] = ev
	s.order = append(s.order, trimmedID)
	return ev, nil
}

func (s *Store) Pending() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Event, 0)
	for _, id := range s.order {
		ev := s.events[id]
		if ev.Status == StatusPending {
			result = append(result, ev)
		}
	}
	return result
}

func (s *Store) MarkPublished(id string, publishedAt time.Time) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return ErrEmptyEventID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	ev, ok := s.events[trimmedID]
	if !ok {
		return ErrEventNotFound
	}
	if ev.Status == StatusPublished {
		return nil
	}

	utcTime := publishedAt.UTC()
	ev.PublishedAt = &utcTime
	ev.Status = StatusPublished
	s.events[trimmedID] = ev
	return nil
}
