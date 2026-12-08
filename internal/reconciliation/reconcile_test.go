package reconciliation_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/reconciliation"
)

func TestReconcile_Outcomes(t *testing.T) {
	internal := []reconciliation.Entry{
		{Reference: "tx-100", Currency: currency.SEK, AmountMinor: 50000},
		{Reference: "tx-101", Currency: currency.EUR, AmountMinor: 12000},
		{Reference: "tx-102", Currency: currency.DKK, AmountMinor: 8000},
	}
	external := []reconciliation.Entry{
		{Reference: "tx-100", Currency: currency.SEK, AmountMinor: 50000},
		{Reference: "tx-101", Currency: currency.EUR, AmountMinor: 15000},
		{Reference: "tx-103", Currency: currency.CHF, AmountMinor: 25000},
	}

	rep, err := reconciliation.Reconcile(internal, external)
	if err != nil {
		t.Fatalf("expected reconcile success, got %v", err)
	}
	if len(rep.Matched) != 1 || rep.Matched[0] != "tx-100" {
		t.Fatalf("unexpected Matched: %+v", rep.Matched)
	}
	if len(rep.MissingInExternal) != 1 || rep.MissingInExternal[0] != "tx-102" {
		t.Fatalf("unexpected MissingInExternal: %+v", rep.MissingInExternal)
	}
	if len(rep.MissingInInternal) != 1 || rep.MissingInInternal[0] != "tx-103" {
		t.Fatalf("unexpected MissingInInternal: %+v", rep.MissingInInternal)
	}
	if len(rep.AmountMismatches) != 1 || rep.AmountMismatches[0].Reference != "tx-101" {
		t.Fatalf("unexpected AmountMismatches: %+v", rep.AmountMismatches)
	}
}

func TestReconcile_ValidationErrors(t *testing.T) {
	if _, err := reconciliation.Reconcile(
		[]reconciliation.Entry{{Reference: "  ", Currency: currency.SEK, AmountMinor: 100}},
		nil,
	); !errors.Is(err, reconciliation.ErrMissingReference) {
		t.Fatalf("expected ErrMissingReference, got %v", err)
	}

	if _, err := reconciliation.Reconcile(
		[]reconciliation.Entry{{Reference: "tx-1", Currency: currency.Code("USD"), AmountMinor: 100}},
		nil,
	); !errors.Is(err, reconciliation.ErrUnsupportedCurrency) {
		t.Fatalf("expected ErrUnsupportedCurrency, got %v", err)
	}

	dup := []reconciliation.Entry{
		{Reference: "tx-dup", Currency: currency.SEK, AmountMinor: 100},
		{Reference: "tx-dup", Currency: currency.SEK, AmountMinor: 200},
	}
	if _, err := reconciliation.Reconcile(dup, nil); !errors.Is(err, reconciliation.ErrDuplicateReference) {
		t.Fatalf("expected ErrDuplicateReference, got %v", err)
	}
}
