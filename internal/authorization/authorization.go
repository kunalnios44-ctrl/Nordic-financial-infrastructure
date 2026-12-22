package authorization

import (
	"errors"
	"strings"
)

type Role string

const (
	RoleOperator Role = "OPERATOR"
	RoleAuditor  Role = "AUDITOR"
	RoleSystem   Role = "SYSTEM"
)

type Permission string

const (
	PermAccountRead    Permission = "account:read"
	PermAccountWrite   Permission = "account:write"
	PermLedgerWrite    Permission = "ledger:write"
	PermPaymentApprove Permission = "payment:approve"
	PermAuditRead      Permission = "audit:read"
)

var (
	ErrMissingSubject = errors.New("authorization subject is required")
	ErrUnknownRole    = errors.New("unknown authorization role")
	ErrForbidden      = errors.New("permission denied for role")
)

type Principal struct {
	SubjectID string
	Role      Role
}

func Authorize(p Principal, perm Permission) error {
	if strings.TrimSpace(p.SubjectID) == "" {
		return ErrMissingSubject
	}
	switch p.Role {
	case RoleSystem:
		switch perm {
		case PermAccountRead, PermAccountWrite, PermLedgerWrite, PermPaymentApprove, PermAuditRead:
			return nil
		default:
			return ErrForbidden
		}
	case RoleOperator:
		switch perm {
		case PermAccountRead, PermAccountWrite, PermPaymentApprove:
			return nil
		default:
			return ErrForbidden
		}
	case RoleAuditor:
		switch perm {
		case PermAccountRead, PermAuditRead:
			return nil
		default:
			return ErrForbidden
		}
	default:
		return ErrUnknownRole
	}
}
