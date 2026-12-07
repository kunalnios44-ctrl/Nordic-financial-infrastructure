package identity

import (
	"errors"
	"testing"
	"time"
)

func TestParseProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want Provider
	}{
		{name: "Sweden BankID", raw: "BANKID_SE", want: BankIDSE},
		{name: "Denmark MitID", raw: "MITID_DK", want: MitIDDK},
		{name: "Finland FTN", raw: "FTN_FI", want: FTNFI},
		{name: "Switzerland SwissID", raw: "SWISSID_CH", want: SwissIDCH},
		{name: "case and whitespace", raw: "  bankid_se \n", want: BankIDSE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseProvider(tt.raw)
			if err != nil {
				t.Fatalf("ParseProvider(%q) returned error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("ParseProvider(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseProviderRejectsUnsupportedValues(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "UNKNOWN", "BANK_ID_SE", "US_ID"} {
		if got, err := ParseProvider(raw); !errors.Is(err, ErrUnsupportedProvider) || got != "" {
			t.Errorf("ParseProvider(%q) = (%q, %v), want (empty, ErrUnsupportedProvider)", raw, got, err)
		}
	}
}

func TestVerifyValidAssertion(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 7, 12, 0, 0, 0, time.UTC)
	a := Assertion{
		SubjectID: "customer-123",
		Provider:  BankIDSE,
		IssuedAt:  now.Add(-time.Minute),
		ExpiresAt: now.Add(time.Minute),
	}
	if err := Verify(a, now); err != nil {
		t.Fatalf("Verify() returned error for valid assertion: %v", err)
	}
}

func TestVerifyRejectsInvalidAssertions(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 7, 12, 0, 0, 0, time.UTC)
	valid := Assertion{
		SubjectID: "customer-123",
		Provider:  BankIDSE,
		IssuedAt:  now.Add(-time.Minute),
		ExpiresAt: now.Add(time.Minute),
	}

	tests := []struct {
		name string
		assertion Assertion
		want error
	}{
		{
			name:      "missing subject",
			assertion: func() Assertion { a := valid; a.SubjectID = " \t "; return a }(),
			want: ErrMissingSubject,
		},
		{
			name:      "unsupported provider",
			assertion: func() Assertion { a := valid; a.Provider = "UNKNOWN"; return a }(),
			want: ErrUnsupportedProvider,
		},
		{
			name:      "zero issued at",
			assertion: func() Assertion { a := valid; a.IssuedAt = time.Time{}; return a }(),
			want: ErrInvalidValidity,
		},
		{
			name:      "zero expiry",
			assertion: func() Assertion { a := valid; a.ExpiresAt = time.Time{}; return a }(),
			want: ErrInvalidValidity,
		},
		{
			name:      "expiry equals issue time",
			assertion: func() Assertion { a := valid; a.ExpiresAt = a.IssuedAt; return a }(),
			want: ErrInvalidValidity,
		},
		{
			name:      "expiry before issue time",
			assertion: func() Assertion { a := valid; a.ExpiresAt = a.IssuedAt.Add(-time.Nanosecond); return a }(),
			want: ErrInvalidValidity,
		},
		{
			name:      "not yet valid",
			assertion: func() Assertion { a := valid; a.IssuedAt = now.Add(time.Nanosecond); return a }(),
			want: ErrAssertionNotYetValid,
		},
		{
			name:      "expired",
			assertion: func() Assertion { a := valid; a.ExpiresAt = now; return a }(),
			want: ErrAssertionExpired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := Verify(tt.assertion, now); !errors.Is(err, tt.want) {
				t.Fatalf("Verify() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestVerifyAcceptsValidityBoundaries(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 7, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		at   time.Time
	}{
		{name: "exactly at issue time", at: now},
		{name: "just before expiry", at: now.Add(-time.Nanosecond)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := Assertion{
				SubjectID: "customer-123",
				Provider:  FTNFI,
				IssuedAt:  now.Add(-time.Minute),
				ExpiresAt: now.Add(time.Minute),
			}
			if tt.name == "exactly at issue time" {
				a.IssuedAt = now
			} else {
				a.ExpiresAt = now.Add(time.Nanosecond)
			}
			if err := Verify(a, tt.at); err != nil {
				t.Fatalf("Verify() returned error at valid boundary: %v", err)
			}
		})
	}
}
