package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

type VendorStore interface {
	ListVendors(context.Context, domain.User) ([]domain.VendorSummary, error)
	AssignVendorToMaintenance(context.Context, string, string, string, time.Time) error
	ListMaintenanceQuotations(context.Context, string, domain.User) ([]domain.MaintenanceQuotation, error)
	SubmitMaintenanceQuotation(context.Context, string, domain.User, SubmitQuotationInput, time.Time) (domain.MaintenanceQuotation, error)
	ReviewMaintenanceQuotation(context.Context, string, domain.User, ReviewQuotationInput, time.Time) (domain.MaintenanceQuotation, error)
	ListMaintenancePhotos(context.Context, string, domain.User) ([]domain.MaintenancePhoto, error)
	AddMaintenancePhoto(context.Context, string, domain.User, AddPhotoInput, time.Time) (domain.MaintenancePhoto, error)
	VerifyMaintenanceCompletion(context.Context, string, domain.User, string, time.Time) (domain.MaintenanceRequest, error)
}

type SubmitQuotationInput struct {
	AmountCents   int64
	EstimatedDays int
	ScopeNotes    string
}

type ReviewQuotationInput struct {
	Status     string
	ReviewNote string
}

type AddPhotoInput struct {
	Stage     string
	Caption   string
	ImageData string
}

type VendorService struct {
	store VendorStore
	now   func() time.Time
}

func NewVendorService(store VendorStore) *VendorService {
	return &VendorService{store: store, now: time.Now}
}

func (s *VendorService) ListVendors(ctx context.Context, user domain.User) ([]domain.VendorSummary, error) {
	if user.Role == domain.RoleTenant {
		return nil, domain.ErrForbidden
	}
	return s.store.ListVendors(ctx, user)
}

func (s *VendorService) AssignVendor(ctx context.Context, user domain.User, requestID, vendorUserID string) error {
	if user.Role != domain.RoleOwner {
		return domain.ErrForbidden
	}
	if !validUUID(requestID) || !validUUID(vendorUserID) {
		return ErrInvalidInput
	}
	return s.store.AssignVendorToMaintenance(ctx, user.ID, requestID, vendorUserID, s.now().UTC())
}

func (s *VendorService) ListQuotations(ctx context.Context, user domain.User, requestID string) ([]domain.MaintenanceQuotation, error) {
	if !validUUID(requestID) {
		return nil, ErrInvalidInput
	}
	return s.store.ListMaintenanceQuotations(ctx, requestID, user)
}

func (s *VendorService) SubmitQuotation(ctx context.Context, user domain.User, requestID string, input SubmitQuotationInput) (domain.MaintenanceQuotation, error) {
	if user.Role != domain.RoleContractor {
		return domain.MaintenanceQuotation{}, domain.ErrForbidden
	}
	if !validUUID(requestID) || input.AmountCents <= 0 || input.EstimatedDays < 1 || input.EstimatedDays > 180 {
		return domain.MaintenanceQuotation{}, ErrInvalidInput
	}
	input.ScopeNotes = strings.TrimSpace(input.ScopeNotes)
	if utf8.RuneCountInString(input.ScopeNotes) < 5 || utf8.RuneCountInString(input.ScopeNotes) > 600 {
		return domain.MaintenanceQuotation{}, ErrInvalidInput
	}
	return s.store.SubmitMaintenanceQuotation(ctx, requestID, user, input, s.now().UTC())
}

func (s *VendorService) ReviewQuotation(ctx context.Context, user domain.User, quotationID string, input ReviewQuotationInput) (domain.MaintenanceQuotation, error) {
	if user.Role != domain.RoleOwner {
		return domain.MaintenanceQuotation{}, domain.ErrForbidden
	}
	if !validUUID(quotationID) {
		return domain.MaintenanceQuotation{}, ErrInvalidInput
	}
	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status != "APPROVED" && status != "REJECTED" {
		return domain.MaintenanceQuotation{}, ErrInvalidInput
	}
	input.Status = status
	input.ReviewNote = strings.TrimSpace(input.ReviewNote)
	if utf8.RuneCountInString(input.ReviewNote) > 400 {
		return domain.MaintenanceQuotation{}, ErrInvalidInput
	}
	return s.store.ReviewMaintenanceQuotation(ctx, quotationID, user, input, s.now().UTC())
}

func (s *VendorService) ListPhotos(ctx context.Context, user domain.User, requestID string) ([]domain.MaintenancePhoto, error) {
	if !validUUID(requestID) {
		return nil, ErrInvalidInput
	}
	return s.store.ListMaintenancePhotos(ctx, requestID, user)
}

func (s *VendorService) AddPhoto(ctx context.Context, user domain.User, requestID string, input AddPhotoInput) (domain.MaintenancePhoto, error) {
	if !validUUID(requestID) {
		return domain.MaintenancePhoto{}, ErrInvalidInput
	}
	stage := strings.ToUpper(strings.TrimSpace(input.Stage))
	if stage != "BEFORE" && stage != "AFTER" {
		return domain.MaintenancePhoto{}, ErrInvalidInput
	}
	input.Stage = stage
	input.Caption = strings.TrimSpace(input.Caption)
	if utf8.RuneCountInString(input.Caption) > 200 || hasControl(input.Caption) {
		return domain.MaintenancePhoto{}, ErrInvalidInput
	}
	if !isValidImageDataURL(input.ImageData) {
		return domain.MaintenancePhoto{}, ErrInvalidInput
	}
	return s.store.AddMaintenancePhoto(ctx, requestID, user, input, s.now().UTC())
}

func (s *VendorService) VerifyCompletion(ctx context.Context, user domain.User, requestID, note string) (domain.MaintenanceRequest, error) {
	if user.Role != domain.RoleOwner {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}
	if !validUUID(requestID) {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > 500 {
		return domain.MaintenanceRequest{}, ErrInvalidInput
	}
	return s.store.VerifyMaintenanceCompletion(ctx, requestID, user, note, s.now().UTC())
}

func isValidImageDataURL(value string) bool {
	if len(value) < 30 || len(value) > 750000 {
		return false
	}
	return strings.HasPrefix(value, "data:image/jpeg;base64,") ||
		strings.HasPrefix(value, "data:image/png;base64,") ||
		strings.HasPrefix(value, "data:image/webp;base64,")
}
