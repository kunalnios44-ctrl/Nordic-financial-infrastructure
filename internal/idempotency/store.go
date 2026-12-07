package idempotency

import (
	"errors"
	"strings"
	"sync"
)

type Record struct {
	Key        string
	RequestKey string
	Response   string
}

var (
	ErrMissingKey     = errors.New("idempotency key is required")
	ErrKeyConflict    = errors.New("idempotency key already used with different request")
	ErrRecordNotFound = errors.New("idempotency record not found")
)

type Store struct {
	mu      sync.Mutex
	records map[string]Record
}

func NewStore() *Store {
	return &Store{
		records: make(map[string]Record),
	}
}

// Reserve reserves key for requestKey. A repeated reservation for the same
// request returns the existing record and reports replay=true.
func (s *Store) Reserve(key, requestKey string) (Record, bool, error) {
	k := strings.TrimSpace(key)
	rk := strings.TrimSpace(requestKey)
	if k == "" {
		return Record{}, false, ErrMissingKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Support the zero value of Store as well as values made with NewStore.
	if s.records == nil {
		s.records = make(map[string]Record)
	}

	if existing, ok := s.records[k]; ok {
		if existing.RequestKey != rk {
			return Record{}, false, ErrKeyConflict
		}
		return existing, true, nil
	}

	rec := Record{
		Key:        k,
		RequestKey: rk,
	}
	s.records[k] = rec
	return rec, false, nil
}

// Complete stores the response for a previously reserved key.
func (s *Store) Complete(key, response string) (Record, error) {
	k := strings.TrimSpace(key)
	if k == "" {
		return Record{}, ErrMissingKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.records[k]
	if !ok {
		return Record{}, ErrRecordNotFound
	}
	rec.Response = response
	s.records[k] = rec
	return rec, nil
}
