package risk_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/risk"
)

func TestEvaluate_Decisions(t *testing.T) {
	policy := risk.DefaultPolicy()

	allowRes, err := risk.Evaluate(policy, currency.SEK, 100000)
	if err != nil {
		t.Fatalf("expected allow evaluation success, got %v", err)
	}
	if allowRes.Decision != risk.Allow {
		t.Fatalf("expected ALLOW, got %s", allowRes.Decision)
	}

	reviewRes, err := risk.Evaluate(policy, currency.EUR, 250000)
	if err != nil {
		t.Fatalf("expected review evaluation success, got %v", err)
	}
	if reviewRes.Decision != risk.Review {
		t.Fatalf("expected REVIEW, got %s", reviewRes.Decision)
	}

	blockRes, err := risk.Evaluate(policy, currency.CHF, 1000000)
	if err != nil {
		t.Fatalf("expected block evaluation success, got %v", err)
	}
	if blockRes.Decision != risk.Block {
		t.Fatalf("expected BLOCK, got %s", blockRes.Decision)
	}
}

func TestEvaluate_ErrorsAndFallback(t *testing.T) {
	if _, err := risk.Evaluate(risk.DefaultPolicy(), currency.Code("USD"), 1000); !errors.Is(err, risk.ErrUnsupportedCurrency) {
		t.Fatalf("expected ErrUnsupportedCurrency, got %v", err)
	}

	if _, err := risk.Evaluate(risk.DefaultPolicy(), currency.DKK, 0); !errors.Is(err, risk.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}

	fallbackRes, err := risk.Evaluate(risk.Policy{ReviewThresholdMinor: -5, BlockThresholdMinor: 1}, currency.SEK, 50000)
	if err != nil {
		t.Fatalf("expected fallback policy evaluation success, got %v", err)
	}
	if fallbackRes.Decision != risk.Allow {
		t.Fatalf("expected ALLOW under fallback policy, got %s", fallbackRes.Decision)
	}
}
