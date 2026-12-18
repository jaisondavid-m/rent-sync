package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/domain"
)

type tenantStoreFake struct{}

func (tenantStoreFake) ListTenantsForOwner(context.Context, string) ([]domain.TenantRecord, error) {
	return nil, nil
}
func (tenantStoreFake) ListTenantsForTenant(context.Context, string) ([]domain.TenantRecord, error) {
	return nil, nil
}
func (tenantStoreFake) RedeemInvitation(_ context.Context, _ string, _ string, _ time.Time) (string, error) {
	return "33333333-3333-4333-8333-333333333301", nil
}
func (tenantStoreFake) AssignTenantToUnit(context.Context, string, AssignTenantInput, time.Time) (domain.Lease, error) {
	return domain.Lease{}, nil
}
func (tenantStoreFake) UpdateLease(context.Context, string, string, UpdateLeaseInput, time.Time) (domain.Lease, error) {
	return domain.Lease{}, nil
}

func TestTenantServiceAuthorizationAndValidation(t *testing.T) {
	svc := NewTenantService(tenantStoreFake{})
	owner := domain.User{ID: "11111111-1111-4111-8111-111111111101", Role: domain.RoleOwner}
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}

	if _, err := svc.RedeemInvitation(context.Background(), owner, "valid-code-123"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("owner RedeemInvitation err = %v, want ErrForbidden", err)
	}
	if _, err := svc.RedeemInvitation(context.Background(), tenant, "short"); !errors.Is(err, domain.ErrInvalidInvitation) {
		t.Fatalf("short code err = %v, want ErrInvalidInvitation", err)
	}
	if _, err := svc.Assign(context.Background(), tenant, AssignTenantInput{
		PropertyID:  "33333333-3333-4333-8333-333333333301",
		UnitID:      "44444444-4444-4444-8444-444444444401",
		TenantEmail: "tenant@rentsync.demo",
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant Assign err = %v, want ErrForbidden", err)
	}
}
