package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListMaintenance(ctx context.Context, userID, role string, filter service.MaintenanceFilter) ([]domain.MaintenanceRequest, error) {
	var args []any
	var where []string

	if role == domain.RoleOwner {
		where = append(where, "p.owner_user_id = ?")
		args = append(args, userID)
	} else if role == domain.RoleContractor {
		where = append(where, "(mr.assigned_vendor_id = ? OR EXISTS (SELECT 1 FROM maintenance_quotations mq WHERE mq.request_id = mr.id AND mq.vendor_user_id = ?) OR (mr.status = 'OPEN' AND mr.assigned_vendor_id IS NULL))")
		args = append(args, userID, userID)
	} else {
		where = append(where, "mr.reporter_user_id = ?")
		args = append(args, userID)
	}
	if filter.PropertyID != "" {
		where = append(where, "mr.property_id = ?")
		args = append(args, filter.PropertyID)
	}
	if filter.Status != "" {
		where = append(where, "mr.status = ?")
		args = append(args, filter.Status)
	}
	if filter.Priority != "" {
		where = append(where, "mr.priority = ?")
		args = append(args, filter.Priority)
	}

	query := `SELECT mr.id, mr.property_id, p.name, mr.unit_id, un.unit_number, un.floor_number,
		mr.reporter_user_id, u.full_name, mr.assigned_to, mr.assigned_vendor_id, mr.room_location, mr.category, mr.priority,
		mr.status, mr.title, mr.description, mr.created_at, mr.updated_at, mr.resolved_at, mr.verified_at
		FROM maintenance_requests mr
		JOIN properties p ON p.id = mr.property_id
		JOIN users u ON u.id = mr.reporter_user_id
		LEFT JOIN units un ON un.id = mr.unit_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY FIELD(mr.status, 'OPEN', 'IN_PROGRESS', 'RESOLVED', 'CANCELLED'),
		FIELD(mr.priority, 'URGENT', 'HIGH', 'MEDIUM', 'LOW'), mr.created_at DESC`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.MaintenanceRequest{}
	for rows.Next() {
		r, err := scanMaintenanceRequest(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (m *MySQL) CreateMaintenance(ctx context.Context, user domain.User, input service.CreateMaintenanceInput, now time.Time) (domain.MaintenanceRequest, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	defer tx.Rollback()

	var ownerID string
	err = tx.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ?`, input.PropertyID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MaintenanceRequest{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if user.Role == domain.RoleOwner {
		if ownerID != user.ID {
			return domain.MaintenanceRequest{}, domain.ErrForbidden
		}
	} else {
		var linked int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM property_tenants WHERE property_id = ? AND tenant_user_id = ? LIMIT 1`,
			input.PropertyID, user.ID).Scan(&linked)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.MaintenanceRequest{}, domain.ErrForbidden
		}
		if err != nil {
			return domain.MaintenanceRequest{}, err
		}
	}

	var unitArg sql.NullString
	if input.UnitID != "" {
		var unitProp string
		err := tx.QueryRowContext(ctx, `SELECT property_id FROM units WHERE id = ?`, input.UnitID).Scan(&unitProp)
		if errors.Is(err, sql.ErrNoRows) || unitProp != input.PropertyID {
			return domain.MaintenanceRequest{}, service.ErrInvalidInput
		}
		if err != nil {
			return domain.MaintenanceRequest{}, err
		}
		unitArg = sql.NullString{String: input.UnitID, Valid: true}
	}

	id, err := newUUID()
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_requests
		(id, property_id, unit_id, reporter_user_id, assigned_to, room_location, category, priority, status, title, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, '', ?, ?, ?, 'OPEN', ?, ?, ?, ?)`,
		id, input.PropertyID, unitArg, user.ID, input.RoomLocation, input.Category, input.Priority, input.Title, input.Description, now, now); err != nil {
		return domain.MaintenanceRequest{}, err
	}

	logID, err := newUUID()
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES (?, ?, ?, '', 'OPEN', 'Request submitted', FALSE, ?)`,
		logID, id, user.ID, now); err != nil {
		return domain.MaintenanceRequest{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.MaintenanceRequest{}, err
	}

	if ownerID != user.ID {
		_ = m.CreateNotification(ctx, ownerID, "MAINTENANCE", "New maintenance request", input.Title+" ("+input.RoomLocation+")", now)
	}

	var unitPtr *string
	if unitArg.Valid {
		unitPtr = &input.UnitID
	}
	return domain.MaintenanceRequest{
		ID:             id,
		PropertyID:     input.PropertyID,
		UnitID:         unitPtr,
		ReporterUserID: user.ID,
		ReporterName:   user.FullName,
		RoomLocation:   input.RoomLocation,
		Category:       input.Category,
		Priority:       input.Priority,
		Status:         "OPEN",
		Title:          input.Title,
		Description:    input.Description,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func (m *MySQL) GetMaintenanceDetail(ctx context.Context, requestID string, user domain.User) (domain.MaintenanceDetail, error) {
	var ownerID string
	row := m.db.QueryRowContext(ctx, `SELECT mr.id, mr.property_id, p.name, mr.unit_id, un.unit_number, un.floor_number,
		mr.reporter_user_id, u.full_name, mr.assigned_to, mr.assigned_vendor_id, mr.room_location, mr.category, mr.priority,
		mr.status, mr.title, mr.description, mr.created_at, mr.updated_at, mr.resolved_at, mr.verified_at, p.owner_user_id
		FROM maintenance_requests mr
		JOIN properties p ON p.id = mr.property_id
		JOIN users u ON u.id = mr.reporter_user_id
		LEFT JOIN units un ON un.id = mr.unit_id
		WHERE mr.id = ?`, requestID)

	var r domain.MaintenanceRequest
	var unitID, unitNumber, assignedVendorID sql.NullString
	var floorNumber sql.NullInt64
	var resolvedAt, verifiedAt sql.NullTime
	err := row.Scan(&r.ID, &r.PropertyID, &r.PropertyName, &unitID, &unitNumber, &floorNumber,
		&r.ReporterUserID, &r.ReporterName, &r.AssignedTo, &assignedVendorID, &r.RoomLocation, &r.Category, &r.Priority,
		&r.Status, &r.Title, &r.Description, &r.CreatedAt, &r.UpdatedAt, &resolvedAt, &verifiedAt, &ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MaintenanceDetail{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MaintenanceDetail{}, err
	}
	if user.Role == domain.RoleOwner && ownerID != user.ID {
		return domain.MaintenanceDetail{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleTenant && r.ReporterUserID != user.ID {
		return domain.MaintenanceDetail{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleContractor {
		assignedMatch := assignedVendorID.Valid && assignedVendorID.String == user.ID
		openBiddable := r.Status == "OPEN" && !assignedVendorID.Valid
		if !assignedMatch && !openBiddable {
			var hasQuote int
			_ = m.db.QueryRowContext(ctx, `SELECT 1 FROM maintenance_quotations WHERE request_id = ? AND vendor_user_id = ? LIMIT 1`,
				requestID, user.ID).Scan(&hasQuote)
			if hasQuote != 1 {
				return domain.MaintenanceDetail{}, domain.ErrForbidden
			}
		}
	}
	if unitID.Valid {
		v := unitID.String
		r.UnitID = &v
	}
	if unitNumber.Valid {
		v := unitNumber.String
		r.UnitNumber = &v
	}
	if assignedVendorID.Valid {
		v := assignedVendorID.String
		r.AssignedVendorID = &v
	}
	if floorNumber.Valid {
		v := int(floorNumber.Int64)
		r.FloorNumber = &v
	}
	if resolvedAt.Valid {
		t := resolvedAt.Time
		r.ResolvedAt = &t
	}
	if verifiedAt.Valid {
		t := verifiedAt.Time
		r.VerifiedAt = &t
	}

	logQuery := `SELECT l.id, l.request_id, l.actor_user_id, u.full_name, l.from_status, l.to_status, l.note, l.is_internal, l.created_at
		FROM maintenance_audit_logs l JOIN users u ON u.id = l.actor_user_id
		WHERE l.request_id = ?`
	if user.Role == domain.RoleTenant {
		logQuery += ` AND l.is_internal = FALSE`
	}
	logQuery += ` ORDER BY l.created_at ASC`

	rows, err := m.db.QueryContext(ctx, logQuery, requestID)
	if err != nil {
		return domain.MaintenanceDetail{}, err
	}
	defer rows.Close()

	history := []domain.MaintenanceAuditLog{}
	for rows.Next() {
		var item domain.MaintenanceAuditLog
		if err := rows.Scan(&item.ID, &item.RequestID, &item.ActorUserID, &item.ActorName,
			&item.FromStatus, &item.ToStatus, &item.Note, &item.IsInternal, &item.CreatedAt); err != nil {
			return domain.MaintenanceDetail{}, err
		}
		history = append(history, item)
	}
	return domain.MaintenanceDetail{Request: r, History: history}, rows.Err()
}

func (m *MySQL) UpdateMaintenance(ctx context.Context, requestID string, user domain.User, input service.UpdateMaintenanceInput, now time.Time) (domain.MaintenanceRequest, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	defer tx.Rollback()

	var ownerID, reporterID, currentStatus, currentAssigned string
	var assignedVendorID sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, mr.reporter_user_id, mr.status, mr.assigned_to, mr.assigned_vendor_id
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE mr.id = ? FOR UPDATE`, requestID).Scan(&ownerID, &reporterID, &currentStatus, &currentAssigned, &assignedVendorID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MaintenanceRequest{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if user.Role == domain.RoleOwner && ownerID != user.ID {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleTenant && reporterID != user.ID {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleContractor && (!assignedVendorID.Valid || assignedVendorID.String != user.ID) {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}

	nextStatus := currentStatus
	if input.Status != "" {
		if !service.IsValidMaintenanceTransition(user.Role, currentStatus, input.Status) {
			return domain.MaintenanceRequest{}, service.ErrInvalidInput
		}
		nextStatus = input.Status
	}

	nextAssigned := currentAssigned
	if user.Role == domain.RoleOwner && input.AssignedTo != "" {
		nextAssigned = input.AssignedTo
	}

	var resolvedAt any
	if nextStatus == "RESOLVED" {
		resolvedAt = now
	}

	if _, err := tx.ExecContext(ctx, `UPDATE maintenance_requests
		SET status = ?, assigned_to = ?, updated_at = ?, resolved_at = ?
		WHERE id = ?`, nextStatus, nextAssigned, now, resolvedAt, requestID); err != nil {
		return domain.MaintenanceRequest{}, err
	}

	if nextStatus != currentStatus || input.Note != "" {
		logID, err := newUUID()
		if err != nil {
			return domain.MaintenanceRequest{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
			(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			logID, requestID, user.ID, currentStatus, nextStatus, input.Note, input.IsInternal, now); err != nil {
			return domain.MaintenanceRequest{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if nextStatus != currentStatus && reporterID != user.ID {
		_ = m.CreateNotification(ctx, reporterID, "MAINTENANCE", "Maintenance status: "+nextStatus, "Your request moved from "+currentStatus+" to "+nextStatus, now)
	}
	detail, err := m.GetMaintenanceDetail(ctx, requestID, user)
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	return detail.Request, nil
}

func scanMaintenanceRequest(row interface{ Scan(...any) error }) (domain.MaintenanceRequest, error) {
	var r domain.MaintenanceRequest
	var unitID, unitNumber, assignedVendorID sql.NullString
	var floorNumber sql.NullInt64
	var resolvedAt, verifiedAt sql.NullTime
	if err := row.Scan(&r.ID, &r.PropertyID, &r.PropertyName, &unitID, &unitNumber, &floorNumber,
		&r.ReporterUserID, &r.ReporterName, &r.AssignedTo, &assignedVendorID, &r.RoomLocation, &r.Category, &r.Priority,
		&r.Status, &r.Title, &r.Description, &r.CreatedAt, &r.UpdatedAt, &resolvedAt, &verifiedAt); err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if unitID.Valid {
		v := unitID.String
		r.UnitID = &v
	}
	if unitNumber.Valid {
		v := unitNumber.String
		r.UnitNumber = &v
	}
	if assignedVendorID.Valid {
		v := assignedVendorID.String
		r.AssignedVendorID = &v
	}
	if floorNumber.Valid {
		v := int(floorNumber.Int64)
		r.FloorNumber = &v
	}
	if resolvedAt.Valid {
		t := resolvedAt.Time
		r.ResolvedAt = &t
	}
	if verifiedAt.Valid {
		t := verifiedAt.Time
		r.VerifiedAt = &t
	}
	return r, nil
}
