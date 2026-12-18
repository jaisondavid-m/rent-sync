package service

import (
	"context"
	"strings"
	"time"

	"server/internal/domain"
)

type TenantStore interface {
	ListTenantsForOwner(context.Context, string) ([]domain.TenantRecord, error)
	ListTenantsForTenant(context.Context, string) ([]domain.TenantRecord, error)
	RedeemInvitation(context.Context, string, string, time.Time) (string, error)
	AssignTenantToUnit(context.Context, string, AssignTenantInput, time.Time) (domain.Lease, error)
	UpdateLease(context.Context, string, string, UpdateLeaseInput, time.Time) (domain.Lease, error)
}

type AssignTenantInput struct {
	PropertyID       string
	UnitID           string
	TenantEmail      string
	MonthlyRentCents int64
	LeaseStart       time.Time
	LeaseEnd         *time.Time
	MoveInStatus     string
}

type UpdateLeaseInput struct {
	MonthlyRentCents int64
	LeaseEnd         *time.Time
	MoveInStatus     string
}

type TenantService struct {
	store TenantStore
	now   func() time.Time
}

func NewTenantService(store TenantStore) *TenantService {
	return &TenantService{store: store, now: time.Now}
}

func (s *TenantService) List(ctx context.Context, user domain.User) ([]domain.TenantRecord, error) {
	if user.Role == domain.RoleOwner {
		return s.store.ListTenantsForOwner(ctx, user.ID)
	}
	return s.store.ListTenantsForTenant(ctx, user.ID)
}

func (s *TenantService) RedeemInvitation(ctx context.Context, user domain.User, code string) (string, error) {
	if user.Role != domain.RoleTenant {
		return "", domain.ErrForbidden
	}
	code = strings.TrimSpace(code)
	if len(code) < 8 || len(code) > 128 || strings.ContainsAny(code, " \t\r\n") {
		return "", domain.ErrInvalidInvitation
	}
	return s.store.RedeemInvitation(ctx, user.ID, HashToken(code), s.now().UTC())
}

func (s *TenantService) Assign(ctx context.Context, user domain.User, input AssignTenantInput) (domain.Lease, error) {
	if user.Role != domain.RoleOwner {
		return domain.Lease{}, domain.ErrForbidden
	}
	if !validUUID(input.PropertyID) || !validUUID(input.UnitID) || input.MonthlyRentCents < 0 {
		return domain.Lease{}, ErrInvalidInput
	}
	email, err := normalizeEmail(input.TenantEmail)
	if err != nil {
		return domain.Lease{}, ErrInvalidInput
	}
	input.TenantEmail = email
	status, ok := normalizeMoveInStatus(input.MoveInStatus)
	if !ok {
		return domain.Lease{}, ErrInvalidInput
	}
	input.MoveInStatus = status
	if input.LeaseStart.IsZero() {
		input.LeaseStart = s.now().UTC()
	}
	if input.LeaseEnd != nil && input.LeaseEnd.Before(input.LeaseStart) {
		return domain.Lease{}, ErrInvalidInput
	}
	return s.store.AssignTenantToUnit(ctx, user.ID, input, s.now().UTC())
}

func (s *TenantService) UpdateLease(ctx context.Context, user domain.User, leaseID string, input UpdateLeaseInput) (domain.Lease, error) {
	if user.Role != domain.RoleOwner {
		return domain.Lease{}, domain.ErrForbidden
	}
	if !validUUID(leaseID) || input.MonthlyRentCents < 0 {
		return domain.Lease{}, ErrInvalidInput
	}
	status, ok := normalizeMoveInStatus(input.MoveInStatus)
	if !ok {
		return domain.Lease{}, ErrInvalidInput
	}
	input.MoveInStatus = status
	return s.store.UpdateLease(ctx, user.ID, leaseID, input, s.now().UTC())
}

func normalizeMoveInStatus(value string) (string, bool) {
	v := strings.ToUpper(strings.TrimSpace(value))
	if v == "" {
		return "ACTIVE", true
	}
	switch v {
	case "PENDING_MOVE_IN", "ACTIVE", "MOVED_OUT":
		return v, true
	default:
		return "", false
	}
}
