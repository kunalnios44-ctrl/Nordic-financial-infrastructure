package ledger

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrEmptyIdempotencyKey = errors.New("idempotency key is required")
	ErrDuplicateEntryID    = errors.New("entry already recorded")
)

type IdempotencyStore struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{
		seen: make(map[string]struct{}),
	}
}

func (s *IdempotencyStore) Claim(key string) error {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ErrEmptyIdempotencyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.seen[trimmed]; exists {
		return ErrDuplicateEntryID
	}

	s.seen[trimmed] = struct{}{}
	return nil
}
