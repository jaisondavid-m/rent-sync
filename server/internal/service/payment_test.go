package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/domain"
)

type paymentStoreFake struct{}

func (paymentStoreFake) ListPayments(context.Context, string, string, PaymentFilter) ([]domain.RentPayment, error) {
	return nil, nil
}
func (paymentStoreFake) CreatePaymentCharge(context.Context, string, CreatePaymentInput, time.Time) (domain.RentPayment, error) {
	return domain.RentPayment{}, nil
}
func (paymentStoreFake) RecordPayment(context.Context, string, string, RecordPaymentInput, time.Time) (domain.RentPayment, error) {
	return domain.RentPayment{}, nil
}

func TestPaymentServiceAuthorizationAndStatusComputation(t *testing.T) {
	svc := NewPaymentService(paymentStoreFake{})
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}

	if _, err := svc.Record(context.Background(), tenant, "55555555-5555-4555-8555-555555555501", RecordPaymentInput{PaidCents: 1000}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant Record err = %v, want ErrForbidden", err)
	}
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	dueFuture := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	duePast := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	if st := ComputePaymentStatus(180000, 180000, duePast, now, ""); st != "PAID" {
		t.Fatalf("got %s, want PAID", st)
	}
	if st := ComputePaymentStatus(180000, 90000, duePast, now, ""); st != "PARTIALLY_PAID" {
		t.Fatalf("got %s, want PARTIALLY_PAID", st)
	}
	if st := ComputePaymentStatus(180000, 0, duePast, now, ""); st != "OVERDUE" {
		t.Fatalf("got %s, want OVERDUE", st)
	}
	if st := ComputePaymentStatus(180000, 0, dueFuture, now, ""); st != "DUE" {
		t.Fatalf("got %s, want DUE", st)
	}
}
