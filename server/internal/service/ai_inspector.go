package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

const LowConfidenceThreshold = 0.65

type AIInspectorStore interface {
	AnalyzeAndSaveAIInspection(context.Context, domain.User, AnalyzeAIInput, string, string, time.Time) (domain.AIInspection, error)
	ListAIInspections(context.Context, domain.User) ([]domain.AIInspection, error)
	ConfirmAIInspection(context.Context, domain.User, string, ConfirmAIInput, time.Time) (domain.AIInspection, error)
	ReviewAIInspection(context.Context, domain.User, string, ReviewAIInput, time.Time) (domain.AIInspection, error)
}

type AnalyzeAIInput struct {
	PropertyID          string
	UnitID              string
	RoomLocation        string
	DetectedDefect      string
	RecommendedCategory string
	EstimatedSeverity   string
	ConfidenceScore     float64
	Detections          []domain.AIDetection
	ModelName           string
	ModelVersion        string
	InferenceRuntime    string
	InferenceLatencyMs  int
	ImageData           string
}

type ConfirmAIInput struct {
	RoomLocation string
	Category     string
	Severity     string
	Title        string
	Description  string
}

type ReviewAIInput struct {
	Status     string
	ReviewNote string
}

type AIUnitContext struct {
	PropertyName      string
	UnitNumber        string
	PastRequestsCount int
	RoomRequestsCount int
	OpenRequestsCount int
	LatestRating      string
	LatestHealthScore int
	LastCategory      string
}

type AIInspectorService struct {
	store AIInspectorStore
	now   func() time.Time
}

func NewAIInspectorService(store AIInspectorStore) *AIInspectorService {
	return &AIInspectorService{store: store, now: time.Now}
}

func (s *AIInspectorService) Analyze(ctx context.Context, user domain.User, input AnalyzeAIInput) (domain.AIInspection, error) {
	if user.Role == domain.RoleContractor {
		return domain.AIInspection{}, domain.ErrForbidden
	}
	if !validUUID(input.PropertyID) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	if input.UnitID != "" && !validUUID(input.UnitID) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.RoomLocation = strings.TrimSpace(input.RoomLocation)
	if utf8.RuneCountInString(input.RoomLocation) < 2 || utf8.RuneCountInString(input.RoomLocation) > 80 || hasControl(input.RoomLocation) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	defect, ok := normalizeDefectType(input.DetectedDefect)
	if !ok {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.DetectedDefect = defect

	cat, ok := normalizeCategory(input.RecommendedCategory)
	if !ok {
		cat = DefaultCategoryForDefect(defect)
	}
	input.RecommendedCategory = cat

	sev, ok := normalizePriority(input.EstimatedSeverity)
	if !ok {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.EstimatedSeverity = sev

	if input.ConfidenceScore < 0 || input.ConfidenceScore > 1 {
		return domain.AIInspection{}, ErrInvalidInput
	}
	if !isValidImageDataURL(input.ImageData) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.ModelName = strings.TrimSpace(input.ModelName)
	input.ModelVersion = strings.TrimSpace(input.ModelVersion)
	input.InferenceRuntime = strings.TrimSpace(input.InferenceRuntime)
	if input.ModelName == "" || input.ModelVersion == "" || input.InferenceRuntime == "" || input.InferenceLatencyMs < 0 {
		return domain.AIInspection{}, ErrInvalidInput
	}
	if len(input.Detections) > 20 {
		input.Detections = input.Detections[:20]
	}

	action := RecommendActionForDefect(defect, cat, input.ConfidenceScore)
	return s.store.AnalyzeAndSaveAIInspection(ctx, user, input, action, "", s.now().UTC())
}

func (s *AIInspectorService) List(ctx context.Context, user domain.User) ([]domain.AIInspection, error) {
	if user.Role == domain.RoleContractor {
		return nil, domain.ErrForbidden
	}
	return s.store.ListAIInspections(ctx, user)
}

func (s *AIInspectorService) Confirm(ctx context.Context, user domain.User, inspectionID string, input ConfirmAIInput) (domain.AIInspection, error) {
	if user.Role == domain.RoleContractor {
		return domain.AIInspection{}, domain.ErrForbidden
	}
	if !validUUID(inspectionID) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.RoomLocation = strings.TrimSpace(input.RoomLocation)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.RoomLocation != "" && (utf8.RuneCountInString(input.RoomLocation) < 2 || utf8.RuneCountInString(input.RoomLocation) > 80 || hasControl(input.RoomLocation)) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	if input.Category != "" {
		cat, ok := normalizeCategory(input.Category)
		if !ok {
			return domain.AIInspection{}, ErrInvalidInput
		}
		input.Category = cat
	}
	if input.Severity != "" {
		sev, ok := normalizePriority(input.Severity)
		if !ok {
			return domain.AIInspection{}, ErrInvalidInput
		}
		input.Severity = sev
	}
	if utf8.RuneCountInString(input.Title) > 140 || utf8.RuneCountInString(input.Description) > 2000 {
		return domain.AIInspection{}, ErrInvalidInput
	}
	return s.store.ConfirmAIInspection(ctx, user, inspectionID, input, s.now().UTC())
}

func (s *AIInspectorService) Review(ctx context.Context, user domain.User, inspectionID string, input ReviewAIInput) (domain.AIInspection, error) {
	if user.Role != domain.RoleOwner {
		return domain.AIInspection{}, domain.ErrForbidden
	}
	if !validUUID(inspectionID) {
		return domain.AIInspection{}, ErrInvalidInput
	}
	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status != "APPROVED" && status != "REJECTED" {
		return domain.AIInspection{}, ErrInvalidInput
	}
	input.Status = status
	input.ReviewNote = strings.TrimSpace(input.ReviewNote)
	if utf8.RuneCountInString(input.ReviewNote) > 400 {
		return domain.AIInspection{}, ErrInvalidInput
	}
	return s.store.ReviewAIInspection(ctx, user, inspectionID, input, s.now().UTC())
}

func BuildDeterministicAIReport(defect, room string, confidence float64, severity string, unitCtx AIUnitContext) string {
	unitLabel := unitCtx.PropertyName
	if unitCtx.UnitNumber != "" {
		unitLabel = fmt.Sprintf("Unit %s (%s)", unitCtx.UnitNumber, unitCtx.PropertyName)
	}
	pct := int(confidence * 100)
	var b strings.Builder
	fmt.Fprintf(&b, "Potential %s detected in %s, %s (%d%% confidence, %s severity).",
		strings.ToLower(strings.ReplaceAll(defect, "_", " ")), unitLabel, room, pct, severity)

	if unitCtx.PastRequestsCount > 0 {
		fmt.Fprintf(&b, " Historical context: %d prior maintenance request(s) recorded for this unit", unitCtx.PastRequestsCount)
		if unitCtx.RoomRequestsCount > 0 {
			fmt.Fprintf(&b, " (%d in %s)", unitCtx.RoomRequestsCount, room)
		}
		if unitCtx.OpenRequestsCount > 0 {
			fmt.Fprintf(&b, ", with %d currently open", unitCtx.OpenRequestsCount)
		}
		b.WriteString(".")
	} else {
		b.WriteString(" No prior maintenance requests recorded for this unit.")
	}

	if unitCtx.LatestRating != "" {
		fmt.Fprintf(&b, " Latest unit inspection rated %s (%d/100).", unitCtx.LatestRating, unitCtx.LatestHealthScore)
	}
	if confidence < LowConfidenceThreshold {
		b.WriteString(" Note: Confidence is below 65%; manual verification is recommended before dispatching a contractor.")
	}
	return b.String()
}

func DefaultCategoryForDefect(defect string) string {
	switch defect {
	case "WATER_LEAKAGE", "WATER_SEEPAGE", "PLUMBING_ISSUE":
		return "PLUMBING"
	case "ELECTRICAL_DAMAGE":
		return "ELECTRICAL"
	case "WALL_CRACK", "CEILING_DAMAGE", "MOLD_DAMPNESS":
		return "STRUCTURAL"
	case "BROKEN_FIXTURE":
		return "APPLIANCE"
	default:
		return "GENERAL"
	}
}

func RecommendActionForDefect(defect, category string, confidence float64) string {
	prefix := ""
	if confidence < LowConfidenceThreshold {
		prefix = "Manual review advised (low confidence): "
	}
	switch defect {
	case "WATER_LEAKAGE", "WATER_SEEPAGE", "PLUMBING_ISSUE":
		return prefix + "Dispatch a PLUMBING contractor to inspect supply valves, pipe joints, and moisture spread."
	case "ELECTRICAL_DAMAGE":
		return prefix + "Dispatch a licensed ELECTRICAL contractor to inspect wiring, MCB/sockets, and thermal safety."
	case "MOLD_DAMPNESS":
		return prefix + "Schedule moisture remediation, ventilation check, and waterproofing inspection (" + category + ")."
	case "WALL_CRACK", "CEILING_DAMAGE":
		return prefix + "Arrange a STRUCTURAL/masonry assessment to check crack depth and surface integrity."
	case "BROKEN_FIXTURE":
		return prefix + "Assign an APPLIANCE/general technician to quote replacement or hardware repair."
	default:
		return prefix + "Assign a " + category + " technician for on-site inspection and repair quotation."
	}
}

func normalizeDefectType(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	switch v {
	case "WATER_LEAKAGE", "WATER_SEEPAGE", "WALL_CRACK", "CEILING_DAMAGE",
		"MOLD_DAMPNESS", "BROKEN_FIXTURE", "ELECTRICAL_DAMAGE", "PLUMBING_ISSUE", "OTHER":
		return v, true
	default:
		return "", false
	}
}
