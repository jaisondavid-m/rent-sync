package domain

import "time"

type ActivityItem struct {
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Timestamp time.Time `json:"timestamp"`
}

type OwnerDashboard struct {
	TotalProperties      int            `json:"totalProperties"`
	TotalUnits           int            `json:"totalUnits"`
	OccupiedUnits        int            `json:"occupiedUnits"`
	VacantUnits          int            `json:"vacantUnits"`
	OccupancyRate        int            `json:"occupancyRate"`
	MonthlyExpectedCents int64          `json:"monthlyExpectedCents"`
	CollectedCents       int64          `json:"collectedCents"`
	OutstandingCents     int64          `json:"outstandingCents"`
	OverdueCents         int64          `json:"overdueCents"`
	OpenMaintenanceCount int            `json:"openMaintenanceCount"`
	UrgentMaintenance    int            `json:"urgentMaintenance"`
	Properties           []Property     `json:"properties"`
	RecentActivity       []ActivityItem `json:"recentActivity"`
}

type TenantDashboard struct {
	Leases               []TenantRecord       `json:"leases"`
	RentDueCents         int64                `json:"rentDueCents"`
	OverdueCents         int64                `json:"overdueCents"`
	OpenMaintenanceCount int                  `json:"openMaintenanceCount"`
	RecentPayments       []RentPayment        `json:"recentPayments"`
	RecentMaintenance    []MaintenanceRequest `json:"recentMaintenance"`
}
