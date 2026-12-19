package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListVendors(ctx context.Context, user domain.User) ([]domain.VendorSummary, error) {
	query := `SELECT
		u.id, u.full_name, u.email, u.phone,
		COALESCE(vp.company_name, u.full_name),
		COALESCE(vp.specialty, 'GENERAL'),
		COALESCE(vp.service_area, ''),
		COALESCE(vp.hourly_rate_cents, 0),
		(SELECT COUNT(*) FROM maintenance_requests mr WHERE mr.assigned_vendor_id = u.id) AS total_assigned,
		(SELECT COUNT(*) FROM maintenance_requests mr WHERE mr.assigned_vendor_id = u.id AND mr.status = 'RESOLVED') AS completed_jobs,
		(SELECT COUNT(*) FROM maintenance_requests mr WHERE mr.assigned_vendor_id = u.id AND mr.verified_at IS NOT NULL) AS verified_jobs,
		(SELECT COUNT(*) FROM maintenance_quotations mq WHERE mq.vendor_user_id = u.id AND mq.status = 'APPROVED') AS approved_quotes,
		COALESCE((SELECT ROUND(AVG(mq.amount_cents)) FROM maintenance_quotations mq WHERE mq.vendor_user_id = u.id), 0) AS avg_quote_cents
		FROM users u
		LEFT JOIN vendor_profiles vp ON vp.user_id = u.id
		WHERE u.user_role = 'CONTRACTOR' AND u.status = 'ACTIVE'`
	var args []any
	if user.Role == domain.RoleContractor {
		query += ` AND u.id = ?`
		args = append(args, user.ID)
	}
	query += ` ORDER BY verified_jobs DESC, completed_jobs DESC, u.full_name ASC`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.VendorSummary{}
	for rows.Next() {
		var v domain.VendorSummary
		if err := rows.Scan(
			&v.UserID, &v.FullName, &v.Email, &v.Phone,
			&v.CompanyName, &v.Specialty, &v.ServiceArea, &v.HourlyRateCents,
			&v.TotalAssigned, &v.CompletedJobs, &v.VerifiedJobs, &v.ApprovedQuotes, &v.AvgQuoteCents,
		); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (m *MySQL) AssignVendorToMaintenance(ctx context.Context, ownerID, requestID, vendorUserID string, now time.Time) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var propOwner, currentStatus, title string
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, mr.status, mr.title
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE mr.id = ? FOR UPDATE`, requestID).Scan(&propOwner, &currentStatus, &title)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if propOwner != ownerID {
		return domain.ErrForbidden
	}

	var vendorName string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(vp.company_name, u.full_name)
		FROM users u LEFT JOIN vendor_profiles vp ON vp.user_id = u.id
		WHERE u.id = ? AND u.user_role = 'CONTRACTOR' AND u.status = 'ACTIVE'`, vendorUserID).Scan(&vendorName)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE maintenance_requests
		SET assigned_vendor_id = ?, assigned_to = ?, updated_at = ?
		WHERE id = ?`, vendorUserID, vendorName, now, requestID); err != nil {
		return err
	}

	logID, err := newUUID()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES (?, ?, ?, ?, ?, ?, FALSE, ?)`,
		logID, requestID, ownerID, currentStatus, currentStatus, "Assigned vendor: "+vendorName, now); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	_ = m.CreateNotification(ctx, vendorUserID, "MAINTENANCE", "New job assigned: "+title, "Assigned by property owner. Submit your quotation or begin work.", now)
	return nil
}

func (m *MySQL) ListMaintenanceQuotations(ctx context.Context, requestID string, user domain.User) ([]domain.MaintenanceQuotation, error) {
	if _, err := m.GetMaintenanceDetail(ctx, requestID, user); err != nil {
		return nil, err
	}

	query := `SELECT mq.id, mq.request_id, mq.vendor_user_id, u.full_name,
		COALESCE(vp.company_name, u.full_name), COALESCE(vp.specialty, 'GENERAL'),
		mq.amount_cents, mq.estimated_days, mq.scope_notes, mq.status, mq.review_note, mq.reviewed_at, mq.created_at
		FROM maintenance_quotations mq
		JOIN users u ON u.id = mq.vendor_user_id
		LEFT JOIN vendor_profiles vp ON vp.user_id = u.id
		WHERE mq.request_id = ?`
	args := []any{requestID}
	if user.Role == domain.RoleContractor {
		query += ` AND mq.vendor_user_id = ?`
		args = append(args, user.ID)
	} else if user.Role == domain.RoleTenant {
		query += ` AND mq.status = 'APPROVED'`
	}
	query += ` ORDER BY mq.created_at DESC`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.MaintenanceQuotation{}
	for rows.Next() {
		var q domain.MaintenanceQuotation
		var reviewedAt sql.NullTime
		if err := rows.Scan(
			&q.ID, &q.RequestID, &q.VendorUserID, &q.VendorName, &q.CompanyName, &q.Specialty,
			&q.AmountCents, &q.EstimatedDays, &q.ScopeNotes, &q.Status, &q.ReviewNote, &reviewedAt, &q.CreatedAt,
		); err != nil {
			return nil, err
		}
		if reviewedAt.Valid {
			t := reviewedAt.Time
			q.ReviewedAt = &t
		}
		list = append(list, q)
	}
	return list, rows.Err()
}

func (m *MySQL) SubmitMaintenanceQuotation(ctx context.Context, requestID string, user domain.User, input service.SubmitQuotationInput, now time.Time) (domain.MaintenanceQuotation, error) {
	detail, err := m.GetMaintenanceDetail(ctx, requestID, user)
	if err != nil {
		return domain.MaintenanceQuotation{}, err
	}

	var ownerID string
	if err := m.db.QueryRowContext(ctx, `SELECT p.owner_user_id FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id WHERE mr.id = ?`, requestID).Scan(&ownerID); err != nil {
		return domain.MaintenanceQuotation{}, err
	}

	id, err := newUUID()
	if err != nil {
		return domain.MaintenanceQuotation{}, err
	}
	if _, err := m.db.ExecContext(ctx, `INSERT INTO maintenance_quotations
		(id, request_id, vendor_user_id, amount_cents, estimated_days, scope_notes, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'PENDING', ?)`,
		id, requestID, user.ID, input.AmountCents, input.EstimatedDays, input.ScopeNotes, now); err != nil {
		return domain.MaintenanceQuotation{}, err
	}

	var companyName, specialty string
	_ = m.db.QueryRowContext(ctx, `SELECT COALESCE(company_name, ''), COALESCE(specialty, 'GENERAL') FROM vendor_profiles WHERE user_id = ?`, user.ID).
		Scan(&companyName, &specialty)
	if companyName == "" {
		companyName = user.FullName
	}

	_ = m.CreateNotification(ctx, ownerID, "MAINTENANCE", "New quotation received", companyName+" quoted on "+detail.Request.Title, now)

	return domain.MaintenanceQuotation{
		ID:            id,
		RequestID:     requestID,
		VendorUserID:  user.ID,
		VendorName:    user.FullName,
		CompanyName:   companyName,
		Specialty:     specialty,
		AmountCents:   input.AmountCents,
		EstimatedDays: input.EstimatedDays,
		ScopeNotes:    input.ScopeNotes,
		Status:        "PENDING",
		CreatedAt:     now,
	}, nil
}

func (m *MySQL) ReviewMaintenanceQuotation(ctx context.Context, quotationID string, user domain.User, input service.ReviewQuotationInput, now time.Time) (domain.MaintenanceQuotation, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MaintenanceQuotation{}, err
	}
	defer tx.Rollback()

	var requestID, vendorID, propOwner, title, reqStatus, vendorCompany string
	err = tx.QueryRowContext(ctx, `SELECT mq.request_id, mq.vendor_user_id, p.owner_user_id, mr.title, mr.status,
		COALESCE(vp.company_name, u.full_name)
		FROM maintenance_quotations mq
		JOIN maintenance_requests mr ON mr.id = mq.request_id
		JOIN properties p ON p.id = mr.property_id
		JOIN users u ON u.id = mq.vendor_user_id
		LEFT JOIN vendor_profiles vp ON vp.user_id = u.id
		WHERE mq.id = ? FOR UPDATE`, quotationID).
		Scan(&requestID, &vendorID, &propOwner, &title, &reqStatus, &vendorCompany)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MaintenanceQuotation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MaintenanceQuotation{}, err
	}
	if propOwner != user.ID {
		return domain.MaintenanceQuotation{}, domain.ErrForbidden
	}

	if _, err := tx.ExecContext(ctx, `UPDATE maintenance_quotations
		SET status = ?, reviewed_by_user_id = ?, review_note = ?, reviewed_at = ?
		WHERE id = ?`, input.Status, user.ID, input.ReviewNote, now, quotationID); err != nil {
		return domain.MaintenanceQuotation{}, err
	}

	if input.Status == "APPROVED" {
		if _, err := tx.ExecContext(ctx, `UPDATE maintenance_quotations
			SET status = 'REJECTED', reviewed_by_user_id = ?, review_note = 'Another quotation was selected', reviewed_at = ?
			WHERE request_id = ? AND id != ? AND status = 'PENDING'`,
			user.ID, now, requestID, quotationID); err != nil {
			return domain.MaintenanceQuotation{}, err
		}
		nextStatus := reqStatus
		if reqStatus == "OPEN" {
			nextStatus = "IN_PROGRESS"
		}
		if _, err := tx.ExecContext(ctx, `UPDATE maintenance_requests
			SET assigned_vendor_id = ?, assigned_to = ?, status = ?, updated_at = ?
			WHERE id = ?`, vendorID, vendorCompany, nextStatus, now, requestID); err != nil {
			return domain.MaintenanceQuotation{}, err
		}
		logID, err := newUUID()
		if err != nil {
			return domain.MaintenanceQuotation{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
			(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
			VALUES (?, ?, ?, ?, ?, ?, FALSE, ?)`,
			logID, requestID, user.ID, reqStatus, nextStatus, "Approved quotation from "+vendorCompany, now); err != nil {
			return domain.MaintenanceQuotation{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.MaintenanceQuotation{}, err
	}

	_ = m.CreateNotification(ctx, vendorID, "MAINTENANCE", "Quotation "+input.Status, "Your quote for "+title+" was "+input.Status, now)

	var q domain.MaintenanceQuotation
	var reviewedAt sql.NullTime
	err = m.db.QueryRowContext(ctx, `SELECT mq.id, mq.request_id, mq.vendor_user_id, u.full_name,
		COALESCE(vp.company_name, u.full_name), COALESCE(vp.specialty, 'GENERAL'),
		mq.amount_cents, mq.estimated_days, mq.scope_notes, mq.status, mq.review_note, mq.reviewed_at, mq.created_at
		FROM maintenance_quotations mq
		JOIN users u ON u.id = mq.vendor_user_id
		LEFT JOIN vendor_profiles vp ON vp.user_id = u.id
		WHERE mq.id = ?`, quotationID).Scan(
		&q.ID, &q.RequestID, &q.VendorUserID, &q.VendorName, &q.CompanyName, &q.Specialty,
		&q.AmountCents, &q.EstimatedDays, &q.ScopeNotes, &q.Status, &q.ReviewNote, &reviewedAt, &q.CreatedAt,
	)
	if reviewedAt.Valid {
		t := reviewedAt.Time
		q.ReviewedAt = &t
	}
	return q, err
}

func (m *MySQL) ListMaintenancePhotos(ctx context.Context, requestID string, user domain.User) ([]domain.MaintenancePhoto, error) {
	if _, err := m.GetMaintenanceDetail(ctx, requestID, user); err != nil {
		return nil, err
	}
	rows, err := m.db.QueryContext(ctx, `SELECT mp.id, mp.request_id, mp.uploaded_by_user_id, u.full_name, mp.stage, mp.caption, mp.image_data, mp.created_at
		FROM maintenance_photos mp JOIN users u ON u.id = mp.uploaded_by_user_id
		WHERE mp.request_id = ? ORDER BY mp.stage ASC, mp.created_at ASC`, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.MaintenancePhoto{}
	for rows.Next() {
		var p domain.MaintenancePhoto
		if err := rows.Scan(&p.ID, &p.RequestID, &p.UploadedBy, &p.UploaderName, &p.Stage, &p.Caption, &p.ImageData, &p.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (m *MySQL) AddMaintenancePhoto(ctx context.Context, requestID string, user domain.User, input service.AddPhotoInput, now time.Time) (domain.MaintenancePhoto, error) {
	if _, err := m.GetMaintenanceDetail(ctx, requestID, user); err != nil {
		return domain.MaintenancePhoto{}, err
	}
	id, err := newUUID()
	if err != nil {
		return domain.MaintenancePhoto{}, err
	}
	if _, err := m.db.ExecContext(ctx, `INSERT INTO maintenance_photos
		(id, request_id, uploaded_by_user_id, stage, caption, image_data, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, requestID, user.ID, input.Stage, input.Caption, input.ImageData, now); err != nil {
		return domain.MaintenancePhoto{}, err
	}
	return domain.MaintenancePhoto{
		ID:           id,
		RequestID:    requestID,
		UploadedBy:   user.ID,
		UploaderName: user.FullName,
		Stage:        input.Stage,
		Caption:      input.Caption,
		ImageData:    input.ImageData,
		CreatedAt:    now,
	}, nil
}

func (m *MySQL) VerifyMaintenanceCompletion(ctx context.Context, requestID string, user domain.User, note string, now time.Time) (domain.MaintenanceRequest, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	defer tx.Rollback()

	var propOwner, reporterID, status, title string
	var vendorID sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, mr.reporter_user_id, mr.assigned_vendor_id, mr.status, mr.title
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE mr.id = ? FOR UPDATE`, requestID).Scan(&propOwner, &reporterID, &vendorID, &status, &title)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MaintenanceRequest{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if propOwner != user.ID {
		return domain.MaintenanceRequest{}, domain.ErrForbidden
	}
	if status != "RESOLVED" {
		return domain.MaintenanceRequest{}, service.ErrInvalidInput
	}

	if _, err := tx.ExecContext(ctx, `UPDATE maintenance_requests
		SET verified_at = ?, verified_by_user_id = ?, updated_at = ?
		WHERE id = ?`, now, user.ID, now, requestID); err != nil {
		return domain.MaintenanceRequest{}, err
	}
	logID, err := newUUID()
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	auditNote := "Owner verified repair completion"
	if note != "" {
		auditNote = note
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES (?, ?, ?, 'RESOLVED', 'RESOLVED', ?, FALSE, ?)`,
		logID, requestID, user.ID, auditNote, now); err != nil {
		return domain.MaintenanceRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MaintenanceRequest{}, err
	}

	if vendorID.Valid {
		_ = m.CreateNotification(ctx, vendorID.String, "MAINTENANCE", "Completion verified", "Owner verified your repair for: "+title, now)
	}
	if reporterID != "" && reporterID != user.ID {
		_ = m.CreateNotification(ctx, reporterID, "MAINTENANCE", "Repair verified", "Your maintenance issue was verified complete: "+title, now)
	}

	detail, err := m.GetMaintenanceDetail(ctx, requestID, user)
	if err != nil {
		return domain.MaintenanceRequest{}, err
	}
	return detail.Request, nil
}
