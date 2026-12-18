package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListInspections(ctx context.Context, userID, role, propertyID string) ([]domain.Inspection, error) {
	query := `SELECT i.id, i.property_id, p.name, i.unit_id, un.unit_number,
		i.inspector_user_id, u.full_name, i.overall_rating, i.health_score, i.notes, i.inspected_at, i.created_at
		FROM inspections i
		JOIN properties p ON p.id = i.property_id
		JOIN users u ON u.id = i.inspector_user_id
		LEFT JOIN units un ON un.id = i.unit_id
		WHERE `
	var args []any
	if role == domain.RoleOwner {
		query += `p.owner_user_id = ?`
		args = append(args, userID)
	} else {
		query += `EXISTS (SELECT 1 FROM property_tenants pt WHERE pt.property_id = i.property_id AND pt.tenant_user_id = ?)`
		args = append(args, userID)
	}
	if propertyID != "" {
		query += ` AND i.property_id = ?`
		args = append(args, propertyID)
	}
	query += ` ORDER BY i.inspected_at DESC`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.Inspection{}
	for rows.Next() {
		var ins domain.Inspection
		var unitID, unitNum sql.NullString
		if err := rows.Scan(
			&ins.ID, &ins.PropertyID, &ins.PropertyName, &unitID, &unitNum,
			&ins.InspectorID, &ins.InspectorName, &ins.OverallRating, &ins.HealthScore,
			&ins.Notes, &ins.InspectedAt, &ins.CreatedAt,
		); err != nil {
			return nil, err
		}
		if unitID.Valid {
			v := unitID.String
			ins.UnitID = &v
		}
		if unitNum.Valid {
			v := unitNum.String
			ins.UnitNumber = &v
		}
		ins.Items = []domain.InspectionItem{}
		list = append(list, ins)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for idx := range list {
		itemRows, err := m.db.QueryContext(ctx, `SELECT id, inspection_id, room_area, rating, notes, defect_detected
			FROM inspection_items WHERE inspection_id = ?`, list[idx].ID)
		if err != nil {
			return nil, err
		}
		for itemRows.Next() {
			var item domain.InspectionItem
			if err := itemRows.Scan(&item.ID, &item.InspectionID, &item.RoomArea, &item.Rating, &item.Notes, &item.DefectDetected); err != nil {
				itemRows.Close()
				return nil, err
			}
			list[idx].Items = append(list[idx].Items, item)
		}
		itemRows.Close()
	}
	return list, nil
}

func (m *MySQL) CreateInspection(ctx context.Context, user domain.User, input service.CreateInspectionInput, healthScore int, overallRating string, now time.Time) (domain.Inspection, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Inspection{}, err
	}
	defer tx.Rollback()

	var ownerID string
	err = tx.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ?`, input.PropertyID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Inspection{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Inspection{}, err
	}
	if ownerID != user.ID {
		return domain.Inspection{}, domain.ErrForbidden
	}

	var unitArg sql.NullString
	if input.UnitID != "" {
		var unitProp string
		err := tx.QueryRowContext(ctx, `SELECT property_id FROM units WHERE id = ?`, input.UnitID).Scan(&unitProp)
		if errors.Is(err, sql.ErrNoRows) || unitProp != input.PropertyID {
			return domain.Inspection{}, service.ErrInvalidInput
		}
		if err != nil {
			return domain.Inspection{}, err
		}
		unitArg = sql.NullString{String: input.UnitID, Valid: true}
	}

	insID, err := newUUID()
	if err != nil {
		return domain.Inspection{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO inspections
		(id, property_id, unit_id, inspector_user_id, overall_rating, health_score, notes, inspected_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		insID, input.PropertyID, unitArg, user.ID, overallRating, healthScore, input.Notes, now, now); err != nil {
		return domain.Inspection{}, err
	}

	itemsOut := make([]domain.InspectionItem, 0, len(input.Items))
	for _, item := range input.Items {
		itemID, err := newUUID()
		if err != nil {
			return domain.Inspection{}, err
		}
		defect := item.Rating == "NEEDS_REPAIR"
		if _, err := tx.ExecContext(ctx, `INSERT INTO inspection_items
			(id, inspection_id, room_area, rating, notes, defect_detected)
			VALUES (?, ?, ?, ?, ?, ?)`,
			itemID, insID, item.RoomArea, item.Rating, item.Notes, defect); err != nil {
			return domain.Inspection{}, err
		}
		itemsOut = append(itemsOut, domain.InspectionItem{
			ID:             itemID,
			InspectionID:   insID,
			RoomArea:       item.RoomArea,
			Rating:         item.Rating,
			Notes:          item.Notes,
			DefectDetected: defect,
		})

		if defect && input.CreateFollowUp {
			reqID, err := newUUID()
			if err != nil {
				return domain.Inspection{}, err
			}
			title := fmt.Sprintf("Inspection defect: %s", item.RoomArea)
			desc := item.Notes
			if desc == "" {
				desc = fmt.Sprintf("Flagged NEEDS_REPAIR during property inspection (%s).", item.RoomArea)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_requests
				(id, property_id, unit_id, reporter_user_id, assigned_to, room_location, category, priority, status, title, description, created_at, updated_at)
				VALUES (?, ?, ?, ?, '', ?, 'GENERAL', 'HIGH', 'OPEN', ?, ?, ?, ?)`,
				reqID, input.PropertyID, unitArg, user.ID, item.RoomArea, title, desc, now, now); err != nil {
				return domain.Inspection{}, err
			}
			logID, err := newUUID()
			if err != nil {
				return domain.Inspection{}, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
				(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
				VALUES (?, ?, ?, '', 'OPEN', 'Auto-created from inspection defect', FALSE, ?)`,
				logID, reqID, user.ID, now); err != nil {
				return domain.Inspection{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.Inspection{}, err
	}

	var unitPtr *string
	if unitArg.Valid {
		unitPtr = &input.UnitID
	}
	return domain.Inspection{
		ID:            insID,
		PropertyID:    input.PropertyID,
		UnitID:        unitPtr,
		InspectorID:   user.ID,
		InspectorName: user.FullName,
		OverallRating: overallRating,
		HealthScore:   healthScore,
		Notes:         input.Notes,
		InspectedAt:   now,
		CreatedAt:     now,
		Items:         itemsOut,
	}, nil
}
