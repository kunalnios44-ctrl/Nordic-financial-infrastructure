package idempotency

import (
	"errors"
	"sync"
	"testing"
)

func TestStoreReserveAndReplay(t *testing.T) {
	store := NewStore()

	first, replay, err := store.Reserve("  order-123  ", "  payload-hash  ")
	if err != nil {
		t.Fatalf("Reserve() error = %v", err)
	}
	if replay {
		t.Fatal("first Reserve() replay = true, want false")
	}
	if first.Key != "order-123" || first.RequestKey != "payload-hash" {
		t.Fatalf("Reserve() record = %+v, want trimmed values", first)
	}

	second, replay, err := store.Reserve("order-123", "payload-hash")
	if err != nil {
		t.Fatalf("repeated Reserve() error = %v", err)
	}
	if !replay {
		t.Fatal("repeated Reserve() replay = false, want true")
	}
	if second != first {
		t.Fatalf("repeated Reserve() record = %+v, want %+v", second, first)
	}
}

func TestStoreRejectsConflictingRequest(t *testing.T) {
	store := NewStore()
	if _, _, err := store.Reserve("order-123", "payload-a"); err != nil {
		t.Fatalf("initial Reserve() error = %v", err)
	}

	_, replay, err := store.Reserve("order-123", "payload-b")
	if !errors.Is(err, ErrKeyConflict) {
		t.Fatalf("Reserve() error = %v, want %v", err, ErrKeyConflict)
	}
	if replay {
		t.Fatal("conflicting Reserve() replay = true, want false")
	}
}

func TestStoreReserveRequiresKey(t *testing.T) {
	store := NewStore()
	_, replay, err := store.Reserve("  ", "payload")
	if !errors.Is(err, ErrMissingKey) {
		t.Fatalf("Reserve() error = %v, want %v", err, ErrMissingKey)
	}
	if replay {
		t.Fatal("Reserve() replay = true, want false")
	}
}

func TestStoreCompleteAndRetrieve(t *testing.T) {
	store := NewStore()
	if _, _, err := store.Reserve("order-123", "payload"); err != nil {
		t.Fatalf("Reserve() error = %v", err)
	}

	got, err := store.Complete(" order-123 ", "accepted")
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if got.Response != "accepted" {
		t.Fatalf("Complete() response = %q, want %q", got.Response, "accepted")
	}

	replayed, isReplay, err := store.Reserve("order-123", "payload")
	if err != nil {
		t.Fatalf("Reserve() after Complete() error = %v", err)
	}
	if !isReplay || replayed.Response != "accepted" {
		t.Fatalf("Reserve() after Complete() = (%+v, %v), want stored response and replay", replayed, isReplay)
	}
}

func TestStoreCompleteRequiresExistingRecord(t *testing.T) {
	store := NewStore()
	_, err := store.Complete("missing", "response")
	if !errors.Is(err, ErrRecordNotFound) {
		t.Fatalf("Complete() error = %v, want %v", err, ErrRecordNotFound)
	}
}

func TestStoreCompleteRequiresKey(t *testing.T) {
	store := NewStore()
	_, err := store.Complete("  ", "response")
	if !errors.Is(err, ErrMissingKey) {
		t.Fatalf("Complete() error = %v, want %v", err, ErrMissingKey)
	}
}

func TestZeroValueStore(t *testing.T) {
	var store Store
	got, replay, err := store.Reserve("zero-value", "payload")
	if err != nil {
		t.Fatalf("Reserve() on zero-value Store error = %v", err)
	}
	if replay || got.Key != "zero-value" {
		t.Fatalf("Reserve() on zero-value Store = (%+v, %v), want new record", got, replay)
	}
}

func TestConcurrentReserveIsRaceSafe(t *testing.T) {
	store := NewStore()
	const workers = 32

	var wg sync.WaitGroup
	wg.Add(workers)
	errs := make(chan error, workers)
	replays := make(chan bool, workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_, replay, err := store.Reserve("shared-key", "same-request")
			errs <- err
			replays <- replay
		}()
	}

	wg.Wait()
	close(errs)
	close(replays)

	for err := range errs {
		if err != nil {
			t.Errorf("concurrent Reserve() error = %v", err)
		}
	}

	newReservations := 0
	for replay := range replays {
		if !replay {
			newReservations++
		}
	}
	if newReservations != 1 {
		t.Errorf("new reservations = %d, want exactly 1", newReservations)
	}
}
