package ledger_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
)

func TestIdempotencyStore_ClaimAndDuplicate(t *testing.T) {
	store := ledger.NewIdempotencyStore()

	if err := store.Claim("tx-1001"); err != nil {
		t.Fatalf("expected first claim to succeed, got %v", err)
	}

	err := store.Claim("tx-1001")
	if !errors.Is(err, ledger.ErrDuplicateEntryID) {
		t.Fatalf("expected ErrDuplicateEntryID on duplicate claim, got %v", err)
	}

	if err := store.Claim("tx-1002"); err != nil {
		t.Fatalf("expected distinct key to succeed, got %v", err)
	}
}

func TestIdempotencyStore_EmptyKey(t *testing.T) {
	store := ledger.NewIdempotencyStore()

	err := store.Claim("   ")
	if !errors.Is(err, ledger.ErrEmptyIdempotencyKey) {
		t.Fatalf("expected ErrEmptyIdempotencyKey, got %v", err)
	}
}
