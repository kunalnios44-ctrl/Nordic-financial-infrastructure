package authorization_test

import (
	"errors"
	"testing"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
)

func TestAuthorize_RolesAndPermissions(t *testing.T) {
	sys := authorization.Principal{SubjectID: "svc-ledger", Role: authorization.RoleSystem}
	for _, perm := range []authorization.Permission{
		authorization.PermAccountRead,
		authorization.PermLedgerWrite,
		authorization.PermPaymentApprove,
		authorization.PermAuditRead,
	} {
		if err := authorization.Authorize(sys, perm); err != nil {
			t.Fatalf("expected system role to allow %q, got %v", perm, err)
		}
	}

	op := authorization.Principal{SubjectID: "op-se-01", Role: authorization.RoleOperator}
	if err := authorization.Authorize(op, authorization.PermPaymentApprove); err != nil {
		t.Fatalf("expected operator to approve payment, got %v", err)
	}
	if err := authorization.Authorize(op, authorization.PermLedgerWrite); !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for operator ledger:write, got %v", err)
	}

	aud := authorization.Principal{SubjectID: "aud-ch-01", Role: authorization.RoleAuditor}
	if err := authorization.Authorize(aud, authorization.PermAuditRead); err != nil {
		t.Fatalf("expected auditor to read audit log, got %v", err)
	}
	if err := authorization.Authorize(aud, authorization.PermPaymentApprove); !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for auditor payment:approve, got %v", err)
	}
}

func TestAuthorize_ValidationErrors(t *testing.T) {
	if err := authorization.Authorize(authorization.Principal{SubjectID: "  ", Role: authorization.RoleSystem}, authorization.PermAccountRead); !errors.Is(err, authorization.ErrMissingSubject) {
		t.Fatalf("expected ErrMissingSubject, got %v", err)
	}

	if err := authorization.Authorize(authorization.Principal{SubjectID: "usr-01", Role: authorization.Role("GUEST")}, authorization.PermAccountRead); !errors.Is(err, authorization.ErrUnknownRole) {
		t.Fatalf("expected ErrUnknownRole, got %v", err)
	}
}
