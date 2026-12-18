package domain

import "time"

type InspectionItem struct {
	ID             string `json:"id"`
	InspectionID   string `json:"inspectionId"`
	RoomArea       string `json:"roomArea"`
	Rating         string `json:"rating"`
	Notes          string `json:"notes"`
	DefectDetected bool   `json:"defectDetected"`
}

type Inspection struct {
	ID            string           `json:"id"`
	PropertyID    string           `json:"propertyId"`
	PropertyName  string           `json:"propertyName,omitempty"`
	UnitID        *string          `json:"unitId,omitempty"`
	UnitNumber    *string          `json:"unitNumber,omitempty"`
	InspectorID   string           `json:"inspectorId"`
	InspectorName string           `json:"inspectorName,omitempty"`
	OverallRating string           `json:"overallRating"`
	HealthScore   int              `json:"healthScore"`
	Notes         string           `json:"notes"`
	InspectedAt   time.Time        `json:"inspectedAt"`
	CreatedAt     time.Time        `json:"createdAt"`
	Items         []InspectionItem `json:"items"`
}
