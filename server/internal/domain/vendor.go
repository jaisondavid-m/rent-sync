package domain

import "time"

type VendorSummary struct {
	UserID          string `json:"userId"`
	FullName        string `json:"fullName"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	CompanyName     string `json:"companyName"`
	Specialty       string `json:"specialty"`
	ServiceArea     string `json:"serviceArea"`
	HourlyRateCents int64  `json:"hourlyRateCents"`
	TotalAssigned   int    `json:"totalAssigned"`
	CompletedJobs   int    `json:"completedJobs"`
	VerifiedJobs    int    `json:"verifiedJobs"`
	ApprovedQuotes  int    `json:"approvedQuotes"`
	AvgQuoteCents   int64  `json:"avgQuoteCents"`
}

type MaintenanceQuotation struct {
	ID            string     `json:"id"`
	RequestID     string     `json:"requestId"`
	VendorUserID  string     `json:"vendorUserId"`
	VendorName    string     `json:"vendorName"`
	CompanyName   string     `json:"companyName"`
	Specialty     string     `json:"specialty"`
	AmountCents   int64      `json:"amountCents"`
	EstimatedDays int        `json:"estimatedDays"`
	ScopeNotes    string     `json:"scopeNotes"`
	Status        string     `json:"status"`
	ReviewNote    string     `json:"reviewNote"`
	ReviewedAt    *time.Time `json:"reviewedAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type MaintenancePhoto struct {
	ID           string    `json:"id"`
	RequestID    string    `json:"requestId"`
	UploadedBy   string    `json:"uploadedBy"`
	UploaderName string    `json:"uploaderName"`
	Stage        string    `json:"stage"`
	Caption      string    `json:"caption"`
	ImageData    string    `json:"imageData"`
	CreatedAt    time.Time `json:"createdAt"`
}
