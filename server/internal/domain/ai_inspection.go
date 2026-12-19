package domain

import "time"

type AIDetection struct {
	Label      string    `json:"label"`
	Confidence float64   `json:"confidence"`
	Severity   string    `json:"severity"`
	BBox       []float64 `json:"bbox"` // [x, y, width, height] normalized 0..1
}

type AIInspection struct {
	ID                   string        `json:"id"`
	PropertyID           string        `json:"propertyId"`
	PropertyName         string        `json:"propertyName,omitempty"`
	UnitID               *string       `json:"unitId,omitempty"`
	UnitNumber           *string       `json:"unitNumber,omitempty"`
	SubmittedByUserID    string        `json:"submittedByUserId"`
	SubmittedByName      string        `json:"submittedByName,omitempty"`
	RoomLocation         string        `json:"roomLocation"`
	DetectedDefect       string        `json:"detectedDefect"`
	RecommendedCategory  string        `json:"recommendedCategory"`
	EstimatedSeverity    string        `json:"estimatedSeverity"`
	ConfidenceScore      float64       `json:"confidenceScore"`
	LowConfidence        bool          `json:"lowConfidence"`
	Detections           []AIDetection `json:"detections"`
	AIReport             string        `json:"aiReport"`
	RecommendedAction    string        `json:"recommendedAction"`
	ModelName            string        `json:"modelName"`
	ModelVersion         string        `json:"modelVersion"`
	InferenceRuntime     string        `json:"inferenceRuntime"`
	InferenceLatencyMs   int           `json:"inferenceLatencyMs"`
	Status               string        `json:"status"`
	MaintenanceRequestID *string       `json:"maintenanceRequestId,omitempty"`
	ImagePhotoID         *string       `json:"imagePhotoId,omitempty"`
	ImageData            string        `json:"imageData,omitempty"`
	ReviewNote           string        `json:"reviewNote"`
	CreatedAt            time.Time     `json:"createdAt"`
	ReviewedAt           *time.Time    `json:"reviewedAt,omitempty"`
}
