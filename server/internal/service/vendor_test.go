package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/domain"
)

type vendorStoreFake struct{}

func (vendorStoreFake) ListVendors(context.Context, domain.User) ([]domain.VendorSummary, error) {
	return nil, nil
}
func (vendorStoreFake) AssignVendorToMaintenance(context.Context, string, string, string, time.Time) error {
	return nil
}
func (vendorStoreFake) ListMaintenanceQuotations(context.Context, string, domain.User) ([]domain.MaintenanceQuotation, error) {
	return nil, nil
}
func (vendorStoreFake) SubmitMaintenanceQuotation(context.Context, string, domain.User, SubmitQuotationInput, time.Time) (domain.MaintenanceQuotation, error) {
	return domain.MaintenanceQuotation{}, nil
}
func (vendorStoreFake) ReviewMaintenanceQuotation(context.Context, string, domain.User, ReviewQuotationInput, time.Time) (domain.MaintenanceQuotation, error) {
	return domain.MaintenanceQuotation{}, nil
}
func (vendorStoreFake) ListMaintenancePhotos(context.Context, string, domain.User) ([]domain.MaintenancePhoto, error) {
	return nil, nil
}
func (vendorStoreFake) AddMaintenancePhoto(context.Context, string, domain.User, AddPhotoInput, time.Time) (domain.MaintenancePhoto, error) {
	return domain.MaintenancePhoto{}, nil
}
func (vendorStoreFake) VerifyMaintenanceCompletion(context.Context, string, domain.User, string, time.Time) (domain.MaintenanceRequest, error) {
	return domain.MaintenanceRequest{}, nil
}

func TestVendorServiceAuthorizationAndValidation(t *testing.T) {
	svc := NewVendorService(vendorStoreFake{})
	owner := domain.User{ID: "11111111-1111-4111-8111-111111111101", Role: domain.RoleOwner}
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}
	contractor := domain.User{ID: "cccccccc-cccc-4ccc-8ccc-ccccccccccc1", Role: domain.RoleContractor}
	reqID := "77777777-7777-4777-8777-777777777701"
	quoteID := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1"

	if _, err := svc.ListVendors(context.Background(), tenant); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant ListVendors err = %v, want ErrForbidden", err)
	}
	if _, err := svc.SubmitQuotation(context.Background(), owner, reqID, SubmitQuotationInput{
		AmountCents: 150000, EstimatedDays: 1, ScopeNotes: "Replace valve",
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("owner SubmitQuotation err = %v, want ErrForbidden", err)
	}
	if _, err := svc.ReviewQuotation(context.Background(), contractor, quoteID, ReviewQuotationInput{Status: "APPROVED"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("contractor ReviewQuotation err = %v, want ErrForbidden", err)
	}
	if _, err := svc.VerifyCompletion(context.Background(), contractor, reqID, "Done"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("contractor VerifyCompletion err = %v, want ErrForbidden", err)
	}
	if _, err := svc.AddPhoto(context.Background(), contractor, reqID, AddPhotoInput{
		Stage: "BEFORE", ImageData: "javascript:alert(1)",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid image data URL err = %v, want ErrInvalidInput", err)
	}
}
