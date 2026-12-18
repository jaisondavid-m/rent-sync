package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

type PropertyStore interface {
	ListPropertiesForUser(context.Context, string, string) ([]domain.Property, error)
	CreatePropertyWithUnits(context.Context, string, CreatePropertyInput, time.Time) (domain.Property, error)
	GetPropertyDetailForUser(context.Context, string, string, string) (domain.PropertyDetail, error)
	UpdateProperty(context.Context, string, string, UpdatePropertyInput, time.Time) (domain.Property, error)
	DeleteProperty(context.Context, string, string) error
	CreateUnit(context.Context, string, string, UnitInput, time.Time) (domain.Unit, error)
	UpdateUnit(context.Context, string, string, string, UnitInput, time.Time) (domain.Unit, error)
	DeleteUnit(context.Context, string, string, string) error
}

type CreatePropertyInput struct {
	Name             string
	Address          string
	PropertyType     string
	Floors           int
	UnitsPerFloor    int
	DefaultRentCents int64
	Description      string
}

type UpdatePropertyInput struct {
	Name         string
	Address      string
	PropertyType string
	Floors       int
	Description  string
}

type UnitInput struct {
	UnitNumber       string
	FloorNumber      int
	Bedrooms         int
	Bathrooms        float64
	MonthlyRentCents int64
	Status           string
}

type PropertyService struct {
	store PropertyStore
	now   func() time.Time
}

func NewPropertyService(store PropertyStore) *PropertyService {
	return &PropertyService{store: store, now: time.Now}
}

func (s *PropertyService) List(ctx context.Context, user domain.User) ([]domain.Property, error) {
	return s.store.ListPropertiesForUser(ctx, user.ID, user.Role)
}

func (s *PropertyService) Create(ctx context.Context, user domain.User, input CreatePropertyInput) (domain.Property, error) {
	if user.Role != domain.RoleOwner {
		return domain.Property{}, domain.ErrForbidden
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Address = strings.TrimSpace(input.Address)
	input.PropertyType = normalizePropertyType(input.PropertyType)
	input.Description = strings.TrimSpace(input.Description)
	if input.Floors == 0 {
		input.Floors = 1
	}
	if utf8.RuneCountInString(input.Name) < 2 || utf8.RuneCountInString(input.Name) > 120 || hasControl(input.Name) ||
		utf8.RuneCountInString(input.Address) < 4 || utf8.RuneCountInString(input.Address) > 255 || hasControl(input.Address) ||
		utf8.RuneCountInString(input.Description) > 500 || hasControl(input.Description) ||
		input.PropertyType == "" || input.Floors < 1 || input.Floors > 100 ||
		input.UnitsPerFloor < 0 || input.UnitsPerFloor > 50 || input.DefaultRentCents < 0 {
		return domain.Property{}, ErrInvalidInput
	}
	return s.store.CreatePropertyWithUnits(ctx, user.ID, input, s.now().UTC())
}

func (s *PropertyService) Get(ctx context.Context, user domain.User, propertyID string) (domain.PropertyDetail, error) {
	if !validUUID(propertyID) {
		return domain.PropertyDetail{}, ErrInvalidInput
	}
	return s.store.GetPropertyDetailForUser(ctx, propertyID, user.ID, user.Role)
}

func (s *PropertyService) Update(ctx context.Context, user domain.User, propertyID string, input UpdatePropertyInput) (domain.Property, error) {
	if user.Role != domain.RoleOwner {
		return domain.Property{}, domain.ErrForbidden
	}
	if !validUUID(propertyID) {
		return domain.Property{}, ErrInvalidInput
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Address = strings.TrimSpace(input.Address)
	input.PropertyType = normalizePropertyType(input.PropertyType)
	input.Description = strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(input.Name) < 2 || utf8.RuneCountInString(input.Name) > 120 || hasControl(input.Name) ||
		utf8.RuneCountInString(input.Address) < 4 || utf8.RuneCountInString(input.Address) > 255 || hasControl(input.Address) ||
		utf8.RuneCountInString(input.Description) > 500 || hasControl(input.Description) ||
		input.PropertyType == "" || input.Floors < 1 || input.Floors > 100 {
		return domain.Property{}, ErrInvalidInput
	}
	return s.store.UpdateProperty(ctx, user.ID, propertyID, input, s.now().UTC())
}

func (s *PropertyService) Delete(ctx context.Context, user domain.User, propertyID string) error {
	if user.Role != domain.RoleOwner {
		return domain.ErrForbidden
	}
	if !validUUID(propertyID) {
		return ErrInvalidInput
	}
	return s.store.DeleteProperty(ctx, user.ID, propertyID)
}

func (s *PropertyService) CreateUnit(ctx context.Context, user domain.User, propertyID string, input UnitInput) (domain.Unit, error) {
	if user.Role != domain.RoleOwner {
		return domain.Unit{}, domain.ErrForbidden
	}
	if !validUUID(propertyID) {
		return domain.Unit{}, ErrInvalidInput
	}
	normalized, ok := normalizeUnitInput(input)
	if !ok {
		return domain.Unit{}, ErrInvalidInput
	}
	return s.store.CreateUnit(ctx, user.ID, propertyID, normalized, s.now().UTC())
}

func (s *PropertyService) UpdateUnit(ctx context.Context, user domain.User, propertyID, unitID string, input UnitInput) (domain.Unit, error) {
	if user.Role != domain.RoleOwner {
		return domain.Unit{}, domain.ErrForbidden
	}
	if !validUUID(propertyID) || !validUUID(unitID) {
		return domain.Unit{}, ErrInvalidInput
	}
	normalized, ok := normalizeUnitInput(input)
	if !ok {
		return domain.Unit{}, ErrInvalidInput
	}
	return s.store.UpdateUnit(ctx, user.ID, propertyID, unitID, normalized, s.now().UTC())
}

func (s *PropertyService) DeleteUnit(ctx context.Context, user domain.User, propertyID, unitID string) error {
	if user.Role != domain.RoleOwner {
		return domain.ErrForbidden
	}
	if !validUUID(propertyID) || !validUUID(unitID) {
		return ErrInvalidInput
	}
	return s.store.DeleteUnit(ctx, user.ID, propertyID, unitID)
}

func normalizePropertyType(value string) string {
	v := strings.ToUpper(strings.TrimSpace(value))
	if v == "" {
		return "APARTMENT"
	}
	switch v {
	case "APARTMENT", "TOWNHOUSE", "SINGLE_FAMILY", "COMMERCIAL", "MIXED_USE":
		return v
	default:
		return ""
	}
}

func normalizeUnitInput(input UnitInput) (UnitInput, bool) {
	input.UnitNumber = strings.TrimSpace(input.UnitNumber)
	if utf8.RuneCountInString(input.UnitNumber) < 1 || utf8.RuneCountInString(input.UnitNumber) > 32 || hasControl(input.UnitNumber) {
		return UnitInput{}, false
	}
	if input.FloorNumber < 0 || input.FloorNumber > 100 {
		return UnitInput{}, false
	}
	if input.Bedrooms < 0 || input.Bedrooms > 20 || input.Bathrooms < 0 || input.Bathrooms > 20 || input.MonthlyRentCents < 0 {
		return UnitInput{}, false
	}
	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status == "" {
		status = "VACANT"
	}
	switch status {
	case "VACANT", "OCCUPIED", "MAINTENANCE":
		input.Status = status
	default:
		return UnitInput{}, false
	}
	return input, true
}
