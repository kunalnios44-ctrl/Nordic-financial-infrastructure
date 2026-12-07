package risk

import (
	"errors"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/currency"
)

type Decision string

const (
	Allow  Decision = "ALLOW"
	Review Decision = "REVIEW"
	Block  Decision = "BLOCK"
)

type Assessment struct {
	Decision Decision
	Reason   string
}

var (
	ErrUnsupportedCurrency = errors.New("unsupported currency for risk evaluation")
	ErrInvalidAmount       = errors.New("transaction amount must be positive")
)

type Policy struct {
	ReviewThresholdMinor int64
	BlockThresholdMinor  int64
}

func DefaultPolicy() Policy {
	return Policy{
		ReviewThresholdMinor: 250000,
		BlockThresholdMinor:  1000000,
	}
}

func Evaluate(policy Policy, curr currency.Code, amountMinor int64) (Assessment, error) {
	if !curr.IsSupported() {
		return Assessment{}, ErrUnsupportedCurrency
	}
	if amountMinor <= 0 {
		return Assessment{}, ErrInvalidAmount
	}
	if policy.ReviewThresholdMinor <= 0 || policy.BlockThresholdMinor < policy.ReviewThresholdMinor {
		policy = DefaultPolicy()
	}

	switch {
	case amountMinor >= policy.BlockThresholdMinor:
		return Assessment{Decision: Block, Reason: "amount_exceeds_block_threshold"}, nil
	case amountMinor >= policy.ReviewThresholdMinor:
		return Assessment{Decision: Review, Reason: "amount_requires_manual_review"}, nil
	default:
		return Assessment{Decision: Allow, Reason: "within_standard_limit"}, nil
	}
}
