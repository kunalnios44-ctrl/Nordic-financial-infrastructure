// Package ledger applies balanced journal entries atomically.
package ledger

import (
	"errors"
	"strings"
	"sync"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/domain"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/account"
	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrNilAccount           = errors.New("account pointer is nil")
	ErrAccountAlreadyExists = errors.New("account is already registered")
)

// Service serializes account registration and journal posting.
type Service struct {
	mu       sync.RWMutex
	accounts map[string]*account.Account
}

func NewService() *Service {
	return &Service{accounts: make(map[string]*account.Account)}
}

// RegisterAccount registers an account without replacing an existing account.
func (s *Service) RegisterAccount(acct *account.Account) error {
	if acct == nil {
		return ErrNilAccount
	}
	if strings.TrimSpace(acct.ID) == "" {
		return account.ErrEmptyAccountID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.accounts[acct.ID]; exists {
		return ErrAccountAlreadyExists
	}
	s.accounts[acct.ID] = acct
	return nil
}

// PostEntry validates and applies every posting as one atomic operation.
// Account balances are staged on copies and are only written back after all
// postings succeed, so a failed entry cannot leave partial balance changes.
func (s *Service) PostEntry(entry domain.JournalEntry) error {
	validated, err := domain.NewJournalEntry(entry.ID, entry.RecordedAt, entry.Postings)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	staged := make(map[string]account.Account, len(validated.Postings))
	for _, posting := range validated.Postings {
		original, ok := s.accounts[posting.AccountID]
		if !ok || original == nil {
			return ErrAccountNotFound
		}

		current, exists := staged[posting.AccountID]
		if !exists {
			current = *original
		}
		if current.Currency != posting.Value.Currency() {
			return money.ErrCurrencyMismatch
		}

		switch posting.Direction {
		case domain.Debit:
			err = current.Debit(posting.Value.Amount())
		case domain.Credit:
			err = current.Credit(posting.Value.Amount())
		default:
			err = domain.ErrInvalidDir
		}
		if err != nil {
			return err
		}
		staged[posting.AccountID] = current
	}

	for id, updated := range staged {
		*s.accounts[id] = updated
	}
	return nil
}
