package repository

import (
	"context"
	"database/sql"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) GetPropertyTwin(ctx context.Context, propertyID string, user domain.User) (domain.PropertyTwin, error) {
	detail, err := m.GetPropertyDetailForUser(ctx, propertyID, user.ID, user.Role)
	if err != nil {
		return domain.PropertyTwin{}, err
	}

	rows, err := m.db.QueryContext(ctx, `SELECT
		u.id, u.unit_number, u.floor_number, u.bedrooms, u.bathrooms, u.monthly_rent_cents, u.status,
		COALESCE(tu.id, '') AS tenant_id,
		COALESCE(tu.full_name, '') AS tenant_name,
		COALESCE(l.move_in_status, '') AS lease_status,
		COALESCE((SELECT rp.status FROM rent_payments rp WHERE rp.unit_id = u.id ORDER BY rp.due_date DESC LIMIT 1), 'NONE') AS rent_status,
		(SELECT COUNT(*) FROM maintenance_requests mr WHERE mr.unit_id = u.id AND mr.status IN ('OPEN', 'IN_PROGRESS')) AS open_maint,
		COALESCE((SELECT i.overall_rating FROM inspections i WHERE i.unit_id = u.id ORDER BY i.inspected_at DESC LIMIT 1), '') AS last_rating
		FROM units u
		LEFT JOIN leases l ON l.unit_id = u.id AND l.move_in_status IN ('ACTIVE', 'PENDING_MOVE_IN')
		LEFT JOIN users tu ON tu.id = l.tenant_user_id
		WHERE u.property_id = ?
		ORDER BY u.floor_number ASC, u.unit_number ASC`, propertyID)
	if err != nil {
		return domain.PropertyTwin{}, err
	}
	defer rows.Close()

	units := []domain.TwinUnit{}
	for rows.Next() {
		var u domain.TwinUnit
		var tenantID, tenantName, leaseStatus, lastRating string
		if err := rows.Scan(
			&u.ID, &u.UnitNumber, &u.FloorNumber, &u.Bedrooms, &u.Bathrooms, &u.MonthlyRentCents, &u.Status,
			&tenantID, &tenantName, &leaseStatus, &u.RentStatus, &u.OpenMaintenanceCount, &lastRating,
		); err != nil {
			return domain.PropertyTwin{}, err
		}
		if user.Role == domain.RoleOwner || tenantID == user.ID {
			u.TenantName = tenantName
			u.LeaseStatus = leaseStatus
		} else {
			u.RentStatus = "PRIVATE"
		}
		u.ConditionRating = "GOOD"
		if lastRating != "" {
			u.ConditionRating = lastRating
		} else if u.OpenMaintenanceCount > 0 {
			u.ConditionRating = "NEEDS_REPAIR"
		}
		units = append(units, u)
	}
	if err := rows.Err(); err != nil {
		return domain.PropertyTwin{}, err
	}

	maint, err := m.ListMaintenance(ctx, user.ID, user.Role, service.MaintenanceFilter{PropertyID: propertyID})
	if err != nil {
		return domain.PropertyTwin{}, err
	}
	inspections, err := m.ListInspections(ctx, user.ID, user.Role, propertyID)
	if err != nil {
		return domain.PropertyTwin{}, err
	}
	aiAll, err := m.ListAIInspections(ctx, user)
	if err != nil {
		return domain.PropertyTwin{}, err
	}
	aiFiltered := []domain.AIInspection{}
	for _, ai := range aiAll {
		if ai.PropertyID == propertyID {
			aiFiltered = append(aiFiltered, ai)
		}
	}

	return domain.PropertyTwin{
		Property:      detail.Property,
		Units:         units,
		Maintenance:   maint,
		Inspections:   inspections,
		AIInspections: aiFiltered,
		Procedural:    true,
	}, nil
}

var _ = sql.ErrNoRows
