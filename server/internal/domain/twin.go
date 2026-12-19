package domain

type TwinUnit struct {
	ID                   string  `json:"id"`
	UnitNumber           string  `json:"unitNumber"`
	FloorNumber          int     `json:"floorNumber"`
	Bedrooms             int     `json:"bedrooms"`
	Bathrooms            float64 `json:"bathrooms"`
	MonthlyRentCents     int64   `json:"monthlyRentCents"`
	Status               string  `json:"status"`
	TenantName           string  `json:"tenantName,omitempty"`
	LeaseStatus          string  `json:"leaseStatus,omitempty"`
	RentStatus           string  `json:"rentStatus"`
	OpenMaintenanceCount int     `json:"openMaintenanceCount"`
	ConditionRating      string  `json:"conditionRating"`
}

type PropertyTwin struct {
	Property      Property             `json:"property"`
	Units         []TwinUnit           `json:"units"`
	Maintenance   []MaintenanceRequest `json:"maintenance"`
	Inspections   []Inspection         `json:"inspections"`
	AIInspections []AIInspection       `json:"aiInspections"`
	Procedural    bool                 `json:"procedural"`
}
