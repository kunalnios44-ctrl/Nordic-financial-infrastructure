package account_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func TestAccount_CreditAndDebit(t *testing.T) {
	acct, err := account.New("acct-01", money.SEK, 10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := acct.Credit(5000); err != nil {
		t.Fatalf("unexpected credit error: %v", err)
	}
	if got := acct.Balance.Amount(); got != 15000 {
		t.Fatalf("expected balance 15000, got %d", got)
	}

	if err := acct.Debit(4000); err != nil {
		t.Fatalf("unexpected debit error: %v", err)
	}
	if got := acct.Balance.Amount(); got != 11000 {
		t.Fatalf("expected balance 11000, got %d", got)
	}
}

func TestAccount_InsufficientFunds(t *testing.T) {
	acct, err := account.New("acct-02", money.EUR, 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = acct.Debit(2500)
	if !errors.Is(err, account.ErrInsufficientFund) {
		t.Fatalf("expected ErrInsufficientFund, got %v", err)
	}
}
