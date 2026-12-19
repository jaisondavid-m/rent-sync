package domain

import "time"

type MaintenanceRequest struct {
	ID               string     `json:"id"`
	PropertyID       string     `json:"propertyId"`
	PropertyName     string     `json:"propertyName,omitempty"`
	UnitID           *string    `json:"unitId,omitempty"`
	UnitNumber       *string    `json:"unitNumber,omitempty"`
	FloorNumber      *int       `json:"floorNumber,omitempty"`
	ReporterUserID   string     `json:"reporterUserId"`
	ReporterName     string     `json:"reporterName,omitempty"`
	AssignedTo       string     `json:"assignedTo"`
	AssignedVendorID *string    `json:"assignedVendorId,omitempty"`
	RoomLocation     string     `json:"roomLocation"`
	Category         string     `json:"category"`
	Priority         string     `json:"priority"`
	Status           string     `json:"status"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	ResolvedAt       *time.Time `json:"resolvedAt,omitempty"`
	VerifiedAt       *time.Time `json:"verifiedAt,omitempty"`
}

type MaintenanceAuditLog struct {
	ID          string    `json:"id"`
	RequestID   string    `json:"requestId"`
	ActorUserID string    `json:"actorUserId"`
	ActorName   string    `json:"actorName,omitempty"`
	FromStatus  string    `json:"fromStatus"`
	ToStatus    string    `json:"toStatus"`
	Note        string    `json:"note"`
	IsInternal  bool      `json:"isInternal"`
	CreatedAt   time.Time `json:"createdAt"`
}

type MaintenanceDetail struct {
	Request MaintenanceRequest    `json:"request"`
	History []MaintenanceAuditLog `json:"history"`
}
