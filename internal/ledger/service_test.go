package ledger_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/ledger"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func newAccount(t *testing.T, id string, currency money.Currency, balance int64) *account.Account {
	t.Helper()
	acct, err := account.New(id, currency, balance)
	if err != nil {
		t.Fatalf("account.New() error = %v", err)
	}
	return &acct
}

func newEntry(t *testing.T, postings ...domain.Posting) domain.JournalEntry {
	t.Helper()
	entry, err := domain.NewJournalEntry("entry-1", time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC), postings)
	if err != nil {
		t.Fatalf("domain.NewJournalEntry() error = %v", err)
	}
	return entry
}

func posting(t *testing.T, id string, direction domain.Direction, amount int64, currency money.Currency) domain.Posting {
	t.Helper()
	value, err := money.New(amount, currency)
	if err != nil {
		t.Fatalf("money.New() error = %v", err)
	}
	return domain.Posting{AccountID: id, Direction: direction, Value: value}
}

func TestPostEntryAppliesBalancedTransfer(t *testing.T) {
	svc := ledger.NewService()
	source := newAccount(t, "source", money.SEK, 1000)
	destination := newAccount(t, "destination", money.SEK, 200)

	if err := svc.RegisterAccount(source); err != nil {
		t.Fatal(err)
	}
	if err := svc.RegisterAccount(destination); err != nil {
		t.Fatal(err)
	}

	entry := newEntry(t,
		posting(t, "source", domain.Debit, 300, money.SEK),
		posting(t, "destination", domain.Credit, 300, money.SEK),
	)
	if err := svc.PostEntry(entry); err != nil {
		t.Fatalf("PostEntry() error = %v", err)
	}
	if got := source.Balance.Amount(); got != 700 {
		t.Fatalf("source balance = %d, want 700", got)
	}
	if got := destination.Balance.Amount(); got != 500 {
		t.Fatalf("destination balance = %d, want 500", got)
	}
}

func TestPostEntryIsAtomicWhenLaterPostingFails(t *testing.T) {
	svc := ledger.NewService()
	source := newAccount(t, "source", money.SEK, 1000)
	destination := newAccount(t, "destination", money.SEK, math.MaxInt64)
	if err := svc.RegisterAccount(source); err != nil {
		t.Fatal(err)
	}
	if err := svc.RegisterAccount(destination); err != nil {
		t.Fatal(err)
	}

	entry := newEntry(t,
		posting(t, "source", domain.Debit, 1, money.SEK),
		posting(t, "destination", domain.Credit, 1, money.SEK),
	)
	err := svc.PostEntry(entry)
	if !errors.Is(err, money.ErrOverflow) {
		t.Fatalf("PostEntry() error = %v, want ErrOverflow", err)
	}
	if got := source.Balance.Amount(); got != 1000 {
		t.Fatalf("source balance changed after failed entry: %d", got)
	}
	if got := destination.Balance.Amount(); got != math.MaxInt64 {
		t.Fatalf("destination balance changed: %d", got)
	}
}

func TestPostEntryRejectsInsufficientFundsWithoutMutation(t *testing.T) {
	svc := ledger.NewService()
	source := newAccount(t, "source", money.EUR, 100)
	destination := newAccount(t, "destination", money.EUR, 0)
	if err := svc.RegisterAccount(source); err != nil {
		t.Fatal(err)
	}
	if err := svc.RegisterAccount(destination); err != nil {
		t.Fatal(err)
	}

	entry := newEntry(t,
		posting(t, "source", domain.Debit, 101, money.EUR),
		posting(t, "destination", domain.Credit, 101, money.EUR),
	)
	err := svc.PostEntry(entry)
	if !errors.Is(err, account.ErrInsufficientFund) {
		t.Fatalf("PostEntry() error = %v, want insufficient funds", err)
	}
	if got := source.Balance.Amount(); got != 100 {
		t.Fatalf("source balance changed: %d", got)
	}
	if got := destination.Balance.Amount(); got != 0 {
		t.Fatalf("destination balance changed: %d", got)
	}
}

func TestPostEntryRejectsUnknownAccount(t *testing.T) {
	svc := ledger.NewService()
	entry := newEntry(t,
		posting(t, "missing", domain.Debit, 10, money.DKK),
		posting(t, "also-missing", domain.Credit, 10, money.DKK),
	)
	if err := svc.PostEntry(entry); !errors.Is(err, ledger.ErrAccountNotFound) {
		t.Fatalf("PostEntry() error = %v, want ErrAccountNotFound", err)
	}
}

func TestPostEntryRejectsCurrencyMismatch(t *testing.T) {
	svc := ledger.NewService()
	source := newAccount(t, "source", money.SEK, 100)
	destination := newAccount(t, "destination", money.EUR, 0)
	if err := svc.RegisterAccount(source); err != nil {
		t.Fatal(err)
	}
	if err := svc.RegisterAccount(destination); err != nil {
		t.Fatal(err)
	}

	entry := newEntry(t,
		posting(t, "source", domain.Debit, 10, money.SEK),
		posting(t, "destination", domain.Credit, 10, money.SEK),
	)
	if err := svc.PostEntry(entry); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("PostEntry() error = %v, want ErrCurrencyMismatch", err)
	}
	if got := source.Balance.Amount(); got != 100 {
		t.Fatalf("source balance changed: %d", got)
	}
}

func TestRegisterAccountRejectsNilAndDuplicate(t *testing.T) {
	svc := ledger.NewService()
	if err := svc.RegisterAccount(nil); !errors.Is(err, ledger.ErrNilAccount) {
		t.Fatalf("RegisterAccount(nil) error = %v, want ErrNilAccount", err)
	}
	acct := newAccount(t, "duplicate", money.NOK, 0)
	if err := svc.RegisterAccount(acct); err != nil {
		t.Fatal(err)
	}
	if err := svc.RegisterAccount(acct); !errors.Is(err, ledger.ErrAccountAlreadyExists) {
		t.Fatalf("duplicate registration error = %v, want ErrAccountAlreadyExists", err)
	}
}
