package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/domain"
)

type propertyStoreFake struct {
	created domain.Property
	err     error
}

func (f *propertyStoreFake) ListPropertiesForUser(context.Context, string, string) ([]domain.Property, error) {
	return nil, f.err
}
func (f *propertyStoreFake) CreatePropertyWithUnits(_ context.Context, ownerID string, input CreatePropertyInput, now time.Time) (domain.Property, error) {
	if f.err != nil {
		return domain.Property{}, f.err
	}
	f.created = domain.Property{
		ID:           "33333333-3333-4333-8333-333333333301",
		OwnerUserID:  ownerID,
		Name:         input.Name,
		Address:      input.Address,
		PropertyType: input.PropertyType,
		Floors:       input.Floors,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return f.created, nil
}
func (f *propertyStoreFake) GetPropertyDetailForUser(context.Context, string, string, string) (domain.PropertyDetail, error) {
	return domain.PropertyDetail{}, f.err
}
func (f *propertyStoreFake) UpdateProperty(context.Context, string, string, UpdatePropertyInput, time.Time) (domain.Property, error) {
	return domain.Property{}, f.err
}
func (f *propertyStoreFake) DeleteProperty(context.Context, string, string) error {
	return f.err
}
func (f *propertyStoreFake) CreateUnit(context.Context, string, string, UnitInput, time.Time) (domain.Unit, error) {
	return domain.Unit{}, f.err
}
func (f *propertyStoreFake) UpdateUnit(context.Context, string, string, string, UnitInput, time.Time) (domain.Unit, error) {
	return domain.Unit{}, f.err
}
func (f *propertyStoreFake) DeleteUnit(context.Context, string, string, string) error {
	return f.err
}

func TestPropertyServiceRejectsTenantMutationsAndInvalidInput(t *testing.T) {
	svc := NewPropertyService(&propertyStoreFake{})
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}
	owner := domain.User{ID: "11111111-1111-4111-8111-111111111101", Role: domain.RoleOwner}

	if _, err := svc.Create(context.Background(), tenant, CreatePropertyInput{
		Name: "Cedar Court", Address: "100 Pine St", Floors: 3,
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant Create err = %v, want ErrForbidden", err)
	}

	if _, err := svc.Create(context.Background(), owner, CreatePropertyInput{
		Name: "A", Address: "100 Pine St", Floors: 3,
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("short name Create err = %v, want ErrInvalidInput", err)
	}

	prop, err := svc.Create(context.Background(), owner, CreatePropertyInput{
		Name: "Cedar Court", Address: "100 Pine St", PropertyType: "apartment", Floors: 3, UnitsPerFloor: 4,
	})
	if err != nil {
		t.Fatalf("valid owner Create err = %v", err)
	}
	if prop.PropertyType != "APARTMENT" || prop.Floors != 3 {
		t.Fatalf("unexpected property: %+v", prop)
	}

	if _, err := svc.Get(context.Background(), owner, "not-a-uuid"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid UUID Get err = %v, want ErrInvalidInput", err)
	}
}
