package domain

import "time"

type RentPayment struct {
	ID            string     `json:"id"`
	LeaseID       string     `json:"leaseId"`
	PropertyID    string     `json:"propertyId"`
	PropertyName  string     `json:"propertyName,omitempty"`
	UnitID        string     `json:"unitId"`
	UnitNumber    string     `json:"unitNumber,omitempty"`
	TenantUserID  string     `json:"tenantUserId"`
	TenantName    string     `json:"tenantName,omitempty"`
	BillingPeriod string     `json:"billingPeriod"`
	DueDate       time.Time  `json:"dueDate"`
	ExpectedCents int64      `json:"expectedCents"`
	PaidCents     int64      `json:"paidCents"`
	Status        string     `json:"status"`
	PaymentMethod string     `json:"paymentMethod"`
	ReferenceCode string     `json:"referenceCode"`
	Notes         string     `json:"notes"`
	PaidAt        *time.Time `json:"paidAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type PaymentSummary struct {
	ExpectedCents    int64 `json:"expectedCents"`
	CollectedCents   int64 `json:"collectedCents"`
	OutstandingCents int64 `json:"outstandingCents"`
	OverdueCents     int64 `json:"overdueCents"`
}
