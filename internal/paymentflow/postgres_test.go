package paymentflow

import (
	"errors"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/money"
)

func validRequest() Request {
	return Request{
		PaymentID: "payment-1", TransactionID: "transaction-1",
		JournalEntryID: "journal-1", OutboxEventID: "event-1",
		FromAccountID: "account-a", ToAccountID: "account-b",
		AmountMinor: 1250, Currency: money.SEK, CreatedAt: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC),
	}
}

func TestValidateBuildsBalancedEntry(t *testing.T) {
	request, entry, err := validate(validRequest())
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if request.AmountMinor != 1250 || len(entry.Postings) != 2 {
		t.Fatalf("unexpected validated transfer: request=%+v entry=%+v", request, entry)
	}
	if entry.Postings[0].Direction != "DEBIT" || entry.Postings[1].Direction != "CREDIT" {
		t.Fatalf("unexpected journal sides: %+v", entry.Postings)
	}
}

func TestValidateRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Request)
		want error
	}{
		{name: "missing payment id", edit: func(r *Request) { r.PaymentID = " " }, want: ErrInvalidRequest},
		{name: "same account", edit: func(r *Request) { r.ToAccountID = r.FromAccountID }, want: ErrSameAccount},
		{name: "non-positive amount", edit: func(r *Request) { r.AmountMinor = 0 }, want: ErrInvalidAmount},
		{name: "unsupported currency", edit: func(r *Request) { r.Currency = "USD" }, want: money.ErrUnsupportedCurrency},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := validRequest()
			test.edit(&request)
			_, _, err := validate(request)
			if !errors.Is(err, test.want) {
				t.Fatalf("validate error = %v, want %v", err, test.want)
			}
		})
	}
}
