package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"server/internal/domain"
)

type aiInspectorStoreFake struct {
	saved domain.AIInspection
}

func (f *aiInspectorStoreFake) AnalyzeAndSaveAIInspection(_ context.Context, user domain.User, input AnalyzeAIInput, action, _ string, now time.Time) (domain.AIInspection, error) {
	report := BuildDeterministicAIReport(input.DetectedDefect, input.RoomLocation, input.ConfidenceScore, input.EstimatedSeverity, AIUnitContext{
		PropertyName:      "Willow Creek Residences",
		UnitNumber:        "201",
		PastRequestsCount: 2,
		RoomRequestsCount: 1,
		LatestRating:      "FAIR",
		LatestHealthScore: 63,
	})
	f.saved = domain.AIInspection{
		ID:                  "dddddddd-dddd-4ddd-8ddd-ddddddddddd1",
		PropertyID:          input.PropertyID,
		SubmittedByUserID:   user.ID,
		RoomLocation:        input.RoomLocation,
		DetectedDefect:      input.DetectedDefect,
		RecommendedCategory: input.RecommendedCategory,
		EstimatedSeverity:   input.EstimatedSeverity,
		ConfidenceScore:     input.ConfidenceScore,
		LowConfidence:       input.ConfidenceScore < LowConfidenceThreshold,
		AIReport:            report,
		RecommendedAction:   action,
		Status:              "ANALYZED",
		CreatedAt:           now,
	}
	return f.saved, nil
}
func (aiInspectorStoreFake) ListAIInspections(context.Context, domain.User) ([]domain.AIInspection, error) {
	return nil, nil
}
func (aiInspectorStoreFake) ConfirmAIInspection(context.Context, domain.User, string, ConfirmAIInput, time.Time) (domain.AIInspection, error) {
	return domain.AIInspection{}, nil
}
func (aiInspectorStoreFake) ReviewAIInspection(context.Context, domain.User, string, ReviewAIInput, time.Time) (domain.AIInspection, error) {
	return domain.AIInspection{}, nil
}

func TestAIInspectorValidationAndAuthorization(t *testing.T) {
	svc := NewAIInspectorService(&aiInspectorStoreFake{})
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}
	contractor := domain.User{ID: "cccccccc-cccc-4ccc-8ccc-ccccccccccc1", Role: domain.RoleContractor}
	propID := "33333333-3333-4333-8333-333333333301"
	validImg := "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0a"

	if _, err := svc.Analyze(context.Background(), contractor, AnalyzeAIInput{PropertyID: propID}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("contractor Analyze err = %v, want ErrForbidden", err)
	}
	if _, err := svc.Analyze(context.Background(), tenant, AnalyzeAIInput{
		PropertyID: propID, RoomLocation: "Bathroom", DetectedDefect: "WATER_SEEPAGE",
		EstimatedSeverity: "HIGH", ConfidenceScore: 0.85,
		ModelName: "mobilenetv2-12-int8", ModelVersion: "1.0", InferenceRuntime: "WASM",
		ImageData: "not-an-image",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid image err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.Review(context.Background(), tenant, "dddddddd-dddd-4ddd-8ddd-ddddddddddd1", ReviewAIInput{Status: "APPROVED"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant Review err = %v, want ErrForbidden", err)
	}

	res, err := svc.Analyze(context.Background(), tenant, AnalyzeAIInput{
		PropertyID: propID, RoomLocation: "Bathroom", DetectedDefect: "WATER_SEEPAGE",
		EstimatedSeverity: "HIGH", ConfidenceScore: 0.58,
		ModelName: "mobilenetv2-12-int8", ModelVersion: "1.0", InferenceRuntime: "WASM",
		ImageData: validImg,
	})
	if err != nil {
		t.Fatalf("valid Analyze err = %v", err)
	}
	if !res.LowConfidence || !strings.Contains(res.AIReport, "Unit 201") {
		t.Fatalf("expected LowConfidence=true and Unit 201 in report, got %+v", res)
	}
}
