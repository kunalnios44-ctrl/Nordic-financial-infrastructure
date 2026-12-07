package customer

import (
	"errors"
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
	if trimmedEmail == "" || !strings.Contains(trimmedEmail, "@") || !strings.Contains(trimmedEmail, ".") {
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
	if c.Status == StatusSuspended {
		return ErrCustomerLocked
	}
	c.Status = StatusVerified
	return nil
}

func (c *Customer) Suspend() {
	c.Status = StatusSuspended
}
