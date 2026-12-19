package domain

import "time"

const (
	RoleOwner      = "OWNER"
	RoleTenant     = "TENANT"
	RoleContractor = "CONTRACTOR"

	StatusPending   = "PENDING"
	StatusActive    = "ACTIVE"
	StatusSuspended = "SUSPENDED"

	TokenVerification  = "VERIFICATION"
	TokenPasswordReset = "PASSWORD_RESET"
)

type User struct {
	ID              string
	FullName        string
	Email           string
	Phone           string
	PasswordHash    string
	Role            string
	Status          string
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
}

type Session struct {
	TokenHash string
	CSRFHash  string
	UserID    string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type Property struct {
	ID                   string    `json:"id"`
	OwnerUserID          string    `json:"ownerUserId,omitempty"`
	Name                 string    `json:"name"`
	Address              string    `json:"address"`
	PropertyType         string    `json:"propertyType"`
	Floors               int       `json:"floors"`
	Description          string    `json:"description"`
	TotalUnits           int       `json:"totalUnits"`
	OccupiedUnits        int       `json:"occupiedUnits"`
	VacantUnits          int       `json:"vacantUnits"`
	MonthlyExpectedCents int64     `json:"monthlyExpectedCents"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

type Unit struct {
	ID               string    `json:"id"`
	PropertyID       string    `json:"propertyId"`
	UnitNumber       string    `json:"unitNumber"`
	FloorNumber      int       `json:"floorNumber"`
	Bedrooms         int       `json:"bedrooms"`
	Bathrooms        float64   `json:"bathrooms"`
	MonthlyRentCents int64     `json:"monthlyRentCents"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type PropertyDetail struct {
	Property Property `json:"property"`
	Units    []Unit   `json:"units"`
}
