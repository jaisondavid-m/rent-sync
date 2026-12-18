package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

var billingPeriodPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

type PaymentStore interface {
	ListPayments(context.Context, string, string, PaymentFilter) ([]domain.RentPayment, error)
	CreatePaymentCharge(context.Context, string, CreatePaymentInput, time.Time) (domain.RentPayment, error)
	RecordPayment(context.Context, string, string, RecordPaymentInput, time.Time) (domain.RentPayment, error)
}

type PaymentFilter struct {
	PropertyID string
	Status     string
}

type CreatePaymentInput struct {
	LeaseID       string
	BillingPeriod string
	DueDate       time.Time
	ExpectedCents int64
}

type RecordPaymentInput struct {
	PaidCents     int64
	Status        string
	PaymentMethod string
	ReferenceCode string
	Notes         string
}

type PaymentService struct {
	store PaymentStore
	now   func() time.Time
}

func NewPaymentService(store PaymentStore) *PaymentService {
	return &PaymentService{store: store, now: time.Now}
}

func (s *PaymentService) List(ctx context.Context, user domain.User, filter PaymentFilter) ([]domain.RentPayment, domain.PaymentSummary, error) {
	if filter.PropertyID != "" && !validUUID(filter.PropertyID) {
		return nil, domain.PaymentSummary{}, ErrInvalidInput
	}
	if filter.Status != "" {
		st, ok := normalizePaymentStatus(filter.Status)
		if !ok {
			return nil, domain.PaymentSummary{}, ErrInvalidInput
		}
		filter.Status = st
	}
	list, err := s.store.ListPayments(ctx, user.ID, user.Role, filter)
	if err != nil {
		return nil, domain.PaymentSummary{}, err
	}
	var summary domain.PaymentSummary
	for _, p := range list {
		summary.ExpectedCents += p.ExpectedCents
		summary.CollectedCents += p.PaidCents
		if p.ExpectedCents > p.PaidCents {
			diff := p.ExpectedCents - p.PaidCents
			summary.OutstandingCents += diff
			if p.Status == "OVERDUE" {
				summary.OverdueCents += diff
			}
		}
	}
	return list, summary, nil
}

func (s *PaymentService) CreateCharge(ctx context.Context, user domain.User, input CreatePaymentInput) (domain.RentPayment, error) {
	if user.Role != domain.RoleOwner {
		return domain.RentPayment{}, domain.ErrForbidden
	}
	if !validUUID(input.LeaseID) || !billingPeriodPattern.MatchString(input.BillingPeriod) || input.ExpectedCents <= 0 {
		return domain.RentPayment{}, ErrInvalidInput
	}
	if input.DueDate.IsZero() {
		return domain.RentPayment{}, ErrInvalidInput
	}
	return s.store.CreatePaymentCharge(ctx, user.ID, input, s.now().UTC())
}

func (s *PaymentService) Record(ctx context.Context, user domain.User, paymentID string, input RecordPaymentInput) (domain.RentPayment, error) {
	if user.Role != domain.RoleOwner {
		return domain.RentPayment{}, domain.ErrForbidden
	}
	if !validUUID(paymentID) || input.PaidCents < 0 {
		return domain.RentPayment{}, ErrInvalidInput
	}
	input.PaymentMethod = strings.TrimSpace(input.PaymentMethod)
	input.ReferenceCode = strings.TrimSpace(input.ReferenceCode)
	input.Notes = strings.TrimSpace(input.Notes)
	if utf8.RuneCountInString(input.PaymentMethod) > 40 || hasControl(input.PaymentMethod) ||
		utf8.RuneCountInString(input.ReferenceCode) > 80 || hasControl(input.ReferenceCode) ||
		utf8.RuneCountInString(input.Notes) > 255 || hasControl(input.Notes) {
		return domain.RentPayment{}, ErrInvalidInput
	}
	if input.Status != "" {
		st, ok := normalizePaymentStatus(input.Status)
		if !ok {
			return domain.RentPayment{}, ErrInvalidInput
		}
		input.Status = st
	}
	return s.store.RecordPayment(ctx, user.ID, paymentID, input, s.now().UTC())
}

func ComputePaymentStatus(expectedCents, paidCents int64, dueDate, now time.Time, requested string) string {
	if requested == "OVERDUE" && paidCents < expectedCents {
		return "OVERDUE"
	}
	if paidCents >= expectedCents {
		return "PAID"
	}
	if paidCents > 0 {
		return "PARTIALLY_PAID"
	}
	if now.After(dueDate.Add(24 * time.Hour)) {
		return "OVERDUE"
	}
	return "DUE"
}

func normalizePaymentStatus(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	switch v {
	case "DUE", "PAID", "OVERDUE", "PARTIALLY_PAID":
		return v, true
	default:
		return "", false
	}
}
