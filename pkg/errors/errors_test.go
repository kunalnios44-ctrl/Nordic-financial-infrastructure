package errors_test

import (
	stderrors "errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/errors"
)

func TestErrors_NewWrapAndCodeOf(t *testing.T) {
	base := stderrors.New("database timeout")
	wrapped := errors.Wrap(errors.CodeConflict, "duplicate settlement batch", base)

	if !stderrors.Is(wrapped, base) {
		t.Fatalf("expected wrapped error to unwrap to base error")
	}
	if errors.CodeOf(wrapped) != errors.CodeConflict {
		t.Fatalf("expected CodeConflict, got %s", errors.CodeOf(wrapped))
	}
	if got := wrapped.Error(); got != "CONFLICT: duplicate settlement batch: database timeout" {
		t.Fatalf("unexpected formatted error: %q", got)
	}

	plain := errors.New(errors.CodeNotFound, "account missing")
	if errors.CodeOf(plain) != errors.CodeNotFound {
		t.Fatalf("expected CodeNotFound, got %s", errors.CodeOf(plain))
	}
	if got := plain.Error(); got != "NOT_FOUND: account missing" {
		t.Fatalf("unexpected plain error string: %q", got)
	}

	if errors.CodeOf(base) != errors.CodeInternal {
		t.Fatalf("expected CodeInternal fallback for stdlib error, got %s", errors.CodeOf(base))
	}
}
