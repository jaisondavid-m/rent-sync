package domain

import "time"

type TenantRecord struct {
	TenantID         string     `json:"tenantId"`
	FullName         string     `json:"fullName"`
	Email            string     `json:"email"`
	Phone            string     `json:"phone"`
	PropertyID       string     `json:"propertyId"`
	PropertyName     string     `json:"propertyName"`
	LeaseID          *string    `json:"leaseId,omitempty"`
	UnitID           *string    `json:"unitId,omitempty"`
	UnitNumber       *string    `json:"unitNumber,omitempty"`
	MonthlyRentCents int64      `json:"monthlyRentCents"`
	LeaseStart       *time.Time `json:"leaseStart,omitempty"`
	LeaseEnd         *time.Time `json:"leaseEnd,omitempty"`
	MoveInStatus     string     `json:"moveInStatus"`
	JoinedAt         time.Time  `json:"joinedAt"`
}

type Lease struct {
	ID               string     `json:"id"`
	PropertyID       string     `json:"propertyId"`
	UnitID           string     `json:"unitId"`
	TenantUserID     string     `json:"tenantUserId"`
	MonthlyRentCents int64      `json:"monthlyRentCents"`
	LeaseStart       time.Time  `json:"leaseStart"`
	LeaseEnd         *time.Time `json:"leaseEnd,omitempty"`
	MoveInStatus     string     `json:"moveInStatus"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}
