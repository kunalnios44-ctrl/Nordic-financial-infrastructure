package ledger_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
)

func TestNewPostgresStoreRejectsNilDatabase(t *testing.T) {
	store, err := ledger.NewPostgresStore(nil)
	if store != nil {
		t.Fatal("NewPostgresStore(nil) returned a store")
	}
	if !errors.Is(err, ledger.ErrNilDatabase) {
		t.Fatalf("NewPostgresStore(nil) error = %v, want ErrNilDatabase", err)
	}
}
