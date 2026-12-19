package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

type MaintenanceStore interface {
	ListMaintenance(context.Context, string, string, MaintenanceFilter) ([]domain.MaintenanceRequest, error)
	CreateMaintenance(context.Context, domain.User, CreateMaintenanceInput, time.Time) (domain.MaintenanceRequest, error)
	GetMaintenanceDetail(context.Context, string, domain.User) (domain.MaintenanceDetail, error)
	UpdateMaintenance(context.Context, string, domain.User, UpdateMaintenanceInput, time.Time) (domain.MaintenanceRequest, error)
}

type MaintenanceFilter struct {
	PropertyID string
	Status     string
	Priority   string
}

type CreateMaintenanceInput struct {
	PropertyID   string
	UnitID       string
	RoomLocation string
	Category     string
	Priority     string
	Title        string
	Description  string
}

type UpdateMaintenanceInput struct {
	Status     string
	AssignedTo string
	Note       string
	IsInternal bool
}

type MaintenanceService struct {
	store MaintenanceStore
	now   func() time.Time
}

func NewMaintenanceService(store MaintenanceStore) *MaintenanceService {
	return &MaintenanceService{store: store, now: time.Now}
}

func (s *MaintenanceService) List(ctx context.Context, user domain.User, filter MaintenanceFilter) ([]domain.MaintenanceRequest, error) {
	if filter.PropertyID != "" && !validUUID(filter.PropertyID) {
		return nil, ErrInvalidInput
	}
	if filter.Status != "" {
		if _, ok := normalizeMaintenanceStatus(filter.Status); !ok {
			return nil, ErrInvalidInput
		}
		filter.Status = strings.ToUpper(strings.TrimSpace(filter.Status))
	}
	if filter.Priority != "" {
		if _, ok := normalizePriority(filter.Priority); !ok {
			return nil, ErrInvalidInput
		}
		filter.Priority = strings.ToUpper(strings.TrimSpace(filter.Priority))
	}
	return s.store.ListMaintenance(ctx, user.ID, user.Role, filter)
}

func (s *MaintenanceService) Create(ctx context.Context, user domain.User, input CreateMaintenanceInput) (domain.MaintenanceRequest, error) {
	if !validUUID(input.PropertyID) {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	if input.UnitID != "" && !validUUID(input.UnitID) {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	input.RoomLocation = strings.TrimSpace(input.RoomLocation)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(input.RoomLocation) < 2 || utf8.RuneCountInString(input.RoomLocation) > 80 || hasControl(input.RoomLocation) ||
		utf8.RuneCountInString(input.Title) < 3 || utf8.RuneCountInString(input.Title) > 140 || hasControl(input.Title) ||
		utf8.RuneCountInString(input.Description) < 5 || utf8.RuneCountInString(input.Description) > 2000 {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	cat, ok := normalizeCategory(input.Category)
	if !ok {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	prio, ok := normalizePriority(input.Priority)
	if !ok {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	input.Category = cat
	input.Priority = prio
	return s.store.CreateMaintenance(ctx, user, input, s.now().UTC())
}

func (s *MaintenanceService) Get(ctx context.Context, user domain.User, requestID string) (domain.MaintenanceDetail, error) {
	if !validUUID(requestID) {
		return domain.MaintenanceDetail{}, ErrInvalidInput
	}
	return s.store.GetMaintenanceDetail(ctx, requestID, user)
}

func (s *MaintenanceService) Update(ctx context.Context, user domain.User, requestID string, input UpdateMaintenanceInput) (domain.MaintenanceRequest, error) {
	if !validUUID(requestID) {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	if input.Status != "" {
		st, ok := normalizeMaintenanceStatus(input.Status)
		if !ok {
			return domain.MaintenanceRequest{}, ErrInvalidInput
		}
		input.Status = st
	}
	input.AssignedTo = strings.TrimSpace(input.AssignedTo)
	input.Note = strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(input.AssignedTo) > 120 || hasControl(input.AssignedTo) ||
		utf8.RuneCountInString(input.Note) > 500 {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	if user.Role == domain.RoleTenant && input.IsInternal {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}
	return s.store.UpdateMaintenance(ctx, requestID, user, input, s.now().UTC())
}

func IsValidMaintenanceTransition(role, fromStatus, toStatus string) bool {
	if toStatus == "" || fromStatus == toStatus {
		return true
	}
	if role == domain.RoleTenant {
		return fromStatus == "OPEN" && toStatus == "CANCELLED"
	}
	if role == domain.RoleContractor {
		return (fromStatus == "OPEN" && toStatus == "IN_PROGRESS") ||
			(fromStatus == "IN_PROGRESS" && toStatus == "RESOLVED")
	}
	switch fromStatus {
	case "OPEN":
		return toStatus == "IN_PROGRESS" || toStatus == "RESOLVED" || toStatus == "CANCELLED"
	case "IN_PROGRESS":
		return toStatus == "OPEN" || toStatus == "RESOLVED" || toStatus == "CANCELLED"
	case "RESOLVED", "CANCELLED":
		return toStatus == "OPEN"
	default:
		return false
	}
}

func normalizeCategory(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	if v == "" {
		return "GENERAL", true
	}
	switch v {
	case "PLUMBING", "ELECTRICAL", "HVAC", "APPLIANCE", "STRUCTURAL", "GENERAL":
		return v, true
	default:
		return "", false
	}
}

func normalizePriority(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	if v == "" {
		return "MEDIUM", true
	}
	switch v {
	case "LOW", "MEDIUM", "HIGH", "URGENT":
		return v, true
	default:
		return "", false
	}
}

func normalizeMaintenanceStatus(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	switch v {
	case "OPEN", "IN_PROGRESS", "RESOLVED", "CANCELLED":
		return v, true
	default:
		return "", false
	}
}
