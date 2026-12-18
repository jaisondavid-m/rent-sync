package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"server/internal/domain"
)

type InspectionStore interface {
	ListInspections(context.Context, string, string, string) ([]domain.Inspection, error)
	CreateInspection(context.Context, domain.User, CreateInspectionInput, int, string, time.Time) (domain.Inspection, error)
}

type InspectionItemInput struct {
	RoomArea string
	Rating   string
	Notes    string
}

type CreateInspectionInput struct {
	PropertyID     string
	UnitID         string
	Notes          string
	CreateFollowUp bool
	Items          []InspectionItemInput
}

type InspectionService struct {
	store InspectionStore
	now   func() time.Time
}

func NewInspectionService(store InspectionStore) *InspectionService {
	return &InspectionService{store: store, now: time.Now}
}

func (s *InspectionService) List(ctx context.Context, user domain.User, propertyID string) ([]domain.Inspection, error) {
	if propertyID != "" && !validUUID(propertyID) {
		return nil, ErrInvalidInput
	}
	return s.store.ListInspections(ctx, user.ID, user.Role, propertyID)
}

func (s *InspectionService) Create(ctx context.Context, user domain.User, input CreateInspectionInput) (domain.Inspection, error) {
	if user.Role != domain.RoleOwner {
		return domain.Inspection{}, domain.ErrForbidden
	}
	if !validUUID(input.PropertyID) || len(input.Items) == 0 || len(input.Items) > 30 {
		return domain.Inspection{}, ErrInvalidInput
	}
	if input.UnitID != "" && !validUUID(input.UnitID) {
		return domain.Inspection{}, ErrInvalidInput
	}
	input.Notes = strings.TrimSpace(input.Notes)
	if utf8.RuneCountInString(input.Notes) > 1000 {
		return domain.Inspection{}, ErrInvalidInput
	}

	normalized := make([]InspectionItemInput, 0, len(input.Items))
	for _, item := range input.Items {
		area := strings.TrimSpace(item.RoomArea)
		rating, ok := normalizeConditionRating(item.Rating)
		notes := strings.TrimSpace(item.Notes)
		if !ok || utf8.RuneCountInString(area) < 2 || utf8.RuneCountInString(area) > 80 || hasControl(area) ||
			utf8.RuneCountInString(notes) > 500 {
			return domain.Inspection{}, ErrInvalidInput
		}
		normalized = append(normalized, InspectionItemInput{RoomArea: area, Rating: rating, Notes: notes})
	}
	input.Items = normalized

	score, overall := ScoreInspection(input.Items)
	return s.store.CreateInspection(ctx, user, input, score, overall, s.now().UTC())
}

// ScoreInspection computes a transparent 0-100 property health score:
// GOOD = 100, FAIR = 65, NEEDS_REPAIR = 25, averaged across all checklist items.
// Overall rating: >= 85 -> GOOD, >= 55 -> FAIR, < 55 -> NEEDS_REPAIR.
func ScoreInspection(items []InspectionItemInput) (int, string) {
	if len(items) == 0 {
		return 100, "GOOD"
	}
	total := 0
	for _, item := range items {
		switch item.Rating {
		case "GOOD":
			total += 100
		case "FAIR":
			total += 65
		case "NEEDS_REPAIR":
			total += 25
		}
	}
	score := total / len(items)
	overall := "NEEDS_REPAIR"
	if score >= 85 {
		overall = "GOOD"
	} else if score >= 55 {
		overall = "FAIR"
	}
	return score, overall
}

func normalizeConditionRating(v string) (string, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	switch v {
	case "GOOD", "FAIR", "NEEDS_REPAIR":
		return v, true
	default:
		return "", false
	}
}
