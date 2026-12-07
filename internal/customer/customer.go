package customer

import (
	"errors"
	"net/mail"
	"strings"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusVerified  Status = "VERIFIED"
	StatusSuspended Status = "SUSPENDED"
)

var (
	ErrEmptyCustomerID = errors.New("customer id is required")
	ErrEmptyFullName   = errors.New("customer full name is required")
	ErrInvalidEmail    = errors.New("valid customer email is required")
	ErrCustomerLocked  = errors.New("customer is suspended")
	ErrInvalidStatus   = errors.New("customer status is invalid")
	ErrNilCustomer     = errors.New("customer is nil")
)

type Customer struct {
	ID       string
	FullName string
	Email    string
	Country  string
	Status   Status
}

func New(id, fullName, email, country string) (Customer, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return Customer{}, ErrEmptyCustomerID
	}

	trimmedName := strings.TrimSpace(fullName)
	if trimmedName == "" {
		return Customer{}, ErrEmptyFullName
	}

	trimmedEmail := strings.TrimSpace(email)
	parsedEmail, err := mail.ParseAddress(trimmedEmail)
	if err != nil || parsedEmail.Address != trimmedEmail {
		return Customer{}, ErrInvalidEmail
	}
	local, domain, found := strings.Cut(trimmedEmail, "@")
	if !found || local == "" || domain == "" || !strings.Contains(domain, ".") {
		return Customer{}, ErrInvalidEmail
	}

	return Customer{
		ID:       trimmedID,
		FullName: trimmedName,
		Email:    strings.ToLower(trimmedEmail),
		Country:  strings.ToUpper(strings.TrimSpace(country)),
		Status:   StatusPending,
	}, nil
}

func (c *Customer) Verify() error {
	if c == nil {
		return ErrNilCustomer
	}

	switch c.Status {
	case StatusSuspended:
		return ErrCustomerLocked
	case StatusPending:
		c.Status = StatusVerified
		return nil
	case StatusVerified:
		return nil
	default:
		return ErrInvalidStatus
	}
}

func (c *Customer) Suspend() {
	if c != nil {
		c.Status = StatusSuspended
	}
}
