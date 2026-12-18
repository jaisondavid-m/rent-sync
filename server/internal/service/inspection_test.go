package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/domain"
)

type inspectionStoreFake struct{}

func (inspectionStoreFake) ListInspections(context.Context, string, string, string) ([]domain.Inspection, error) {
	return nil, nil
}
func (inspectionStoreFake) CreateInspection(context.Context, domain.User, CreateInspectionInput, int, string, time.Time) (domain.Inspection, error) {
	return domain.Inspection{}, nil
}

func TestInspectionScoringAndAuthorization(t *testing.T) {
	score, rating := ScoreInspection([]InspectionItemInput{
		{RoomArea: "Kitchen", Rating: "GOOD"},
		{RoomArea: "Bathroom", Rating: "GOOD"},
	})
	if score != 100 || rating != "GOOD" {
		t.Fatalf("got (%d, %s), want (100, GOOD)", score, rating)
	}

	score, rating = ScoreInspection([]InspectionItemInput{
		{RoomArea: "Kitchen", Rating: "GOOD"},
		{RoomArea: "Bathroom", Rating: "NEEDS_REPAIR"},
	})
	if score != 62 || rating != "FAIR" {
		t.Fatalf("got (%d, %s), want (62, FAIR)", score, rating)
	}

	svc := NewInspectionService(inspectionStoreFake{})
	tenant := domain.User{ID: "22222222-2222-4222-8222-222222222201", Role: domain.RoleTenant}
	if _, err := svc.Create(context.Background(), tenant, CreateInspectionInput{
		PropertyID: "33333333-3333-4333-8333-333333333301",
		Items:      []InspectionItemInput{{RoomArea: "Kitchen", Rating: "GOOD"}},
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant Create inspection err = %v, want ErrForbidden", err)
	}
}
