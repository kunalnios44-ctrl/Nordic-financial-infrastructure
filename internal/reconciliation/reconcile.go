package reconciliation

import (
	"errors"
	"strings"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

type Entry struct {
	Reference   string
	Currency    currency.Code
	AmountMinor int64
}

type Mismatch struct {
	Reference        string
	InternalCurrency currency.Code
	ExternalCurrency currency.Code
	InternalMinor    int64
	ExternalMinor    int64
}

type Report struct {
	Matched           []string
	MissingInExternal []string
	MissingInInternal []string
	AmountMismatches  []Mismatch
}

var (
	ErrMissingReference    = errors.New("reconciliation entry reference is required")
	ErrUnsupportedCurrency = errors.New("unsupported currency in reconciliation entry")
	ErrDuplicateReference  = errors.New("duplicate reference in reconciliation batch")
)

func Reconcile(internalEntries, externalEntries []Entry) (Report, error) {
	intMap, err := indexEntries(internalEntries)
	if err != nil {
		return Report{}, err
	}
	extMap, err := indexEntries(externalEntries)
	if err != nil {
		return Report{}, err
	}

	var rep Report
	for _, e := range internalEntries {
		ref := strings.TrimSpace(e.Reference)
		internal, ok := intMap[ref]
		if !ok {
			// indexEntries validates every entry, so this is unreachable.
			continue
		}

		external, ok := extMap[ref]
		if !ok {
			rep.MissingInExternal = append(rep.MissingInExternal, ref)
			continue
		}

		if internal.Currency != external.Currency || internal.AmountMinor != external.AmountMinor {
			rep.AmountMismatches = append(rep.AmountMismatches, Mismatch{
				Reference:        ref,
				InternalCurrency: internal.Currency,
				ExternalCurrency: external.Currency,
				InternalMinor:    internal.AmountMinor,
				ExternalMinor:    external.AmountMinor,
			})
			continue
		}

		rep.Matched = append(rep.Matched, ref)
	}

	for _, e := range externalEntries {
		ref := strings.TrimSpace(e.Reference)
		if _, ok := intMap[ref]; !ok {
			rep.MissingInInternal = append(rep.MissingInInternal, ref)
		}
	}

	return rep, nil
}

func indexEntries(entries []Entry) (map[string]Entry, error) {
	idx := make(map[string]Entry, len(entries))
	for _, e := range entries {
		ref := strings.TrimSpace(e.Reference)
		if ref == "" {
			return nil, ErrMissingReference
		}

		normalizedCurrency, err := currency.Parse(string(e.Currency))
		if err != nil {
			return nil, ErrUnsupportedCurrency
		}

		if _, dup := idx[ref]; dup {
			return nil, ErrDuplicateReference
		}

		e.Reference = ref
		e.Currency = normalizedCurrency
		idx[ref] = e
	}
	return idx, nil
}
