package domain

import "time"

const (
	RoleOwner  = "OWNER"
	RoleTenant = "TENANT"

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
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"createdAt"`
}
