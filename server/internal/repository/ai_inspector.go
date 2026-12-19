package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) AnalyzeAndSaveAIInspection(ctx context.Context, user domain.User, input service.AnalyzeAIInput, recommendedAction, _ string, now time.Time) (domain.AIInspection, error) {
	var ownerID, propName string
	err := m.db.QueryRowContext(ctx, `SELECT owner_user_id, name FROM properties WHERE id = ?`, input.PropertyID).Scan(&ownerID, &propName)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AIInspection{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AIInspection{}, err
	}
	if user.Role == domain.RoleOwner {
		if ownerID != user.ID {
			return domain.AIInspection{}, domain.ErrForbidden
		}
	} else {
		var linked int
		err := m.db.QueryRowContext(ctx, `SELECT 1 FROM property_tenants WHERE property_id = ? AND tenant_user_id = ? LIMIT 1`,
			input.PropertyID, user.ID).Scan(&linked)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AIInspection{}, domain.ErrForbidden
		}
		if err != nil {
			return domain.AIInspection{}, err
		}
	}

	unitCtx := service.AIUnitContext{PropertyName: propName}
	var unitArg sql.NullString
	if input.UnitID != "" {
		var unitProp, unitNum string
		err := m.db.QueryRowContext(ctx, `SELECT property_id, unit_number FROM units WHERE id = ?`, input.UnitID).Scan(&unitProp, &unitNum)
		if errors.Is(err, sql.ErrNoRows) || unitProp != input.PropertyID {
			return domain.AIInspection{}, service.ErrInvalidInput
		}
		if err != nil {
			return domain.AIInspection{}, err
		}
		unitArg = sql.NullString{String: input.UnitID, Valid: true}
		unitCtx.UnitNumber = unitNum

		_ = m.db.QueryRowContext(ctx, `SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN LOWER(room_location) = LOWER(?) THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status IN ('OPEN','IN_PROGRESS') THEN 1 ELSE 0 END), 0)
			FROM maintenance_requests WHERE unit_id = ?`, input.RoomLocation, input.UnitID).
			Scan(&unitCtx.PastRequestsCount, &unitCtx.RoomRequestsCount, &unitCtx.OpenRequestsCount)

		_ = m.db.QueryRowContext(ctx, `SELECT overall_rating, health_score FROM inspections
			WHERE unit_id = ? ORDER BY inspected_at DESC LIMIT 1`, input.UnitID).
			Scan(&unitCtx.LatestRating, &unitCtx.LatestHealthScore)
	}

	report := service.BuildDeterministicAIReport(input.DetectedDefect, input.RoomLocation, input.ConfidenceScore, input.EstimatedSeverity, unitCtx)
	detectionsBytes, err := json.Marshal(input.Detections)
	if err != nil {
		detectionsBytes = []byte("[]")
	}

	id, err := newUUID()
	if err != nil {
		return domain.AIInspection{}, err
	}
	if _, err := m.db.ExecContext(ctx, `INSERT INTO ai_inspections
		(id, property_id, unit_id, submitted_by_user_id, room_location, detected_defect, recommended_category,
		estimated_severity, confidence_score, detections_json, ai_report, recommended_action, model_name,
		model_version, inference_runtime, inference_latency_ms, status, draft_image_data, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ANALYZED', ?, ?)`,
		id, input.PropertyID, unitArg, user.ID, input.RoomLocation, input.DetectedDefect, input.RecommendedCategory,
		input.EstimatedSeverity, input.ConfidenceScore, string(detectionsBytes), report, recommendedAction,
		input.ModelName, input.ModelVersion, input.InferenceRuntime, input.InferenceLatencyMs, input.ImageData, now); err != nil {
		return domain.AIInspection{}, err
	}

	var unitPtr *string
	var unitNumPtr *string
	if unitArg.Valid {
		unitPtr = &input.UnitID
		unitNumPtr = &unitCtx.UnitNumber
	}
	return domain.AIInspection{
		ID:                  id,
		PropertyID:          input.PropertyID,
		PropertyName:        propName,
		UnitID:              unitPtr,
		UnitNumber:          unitNumPtr,
		SubmittedByUserID:   user.ID,
		SubmittedByName:     user.FullName,
		RoomLocation:        input.RoomLocation,
		DetectedDefect:      input.DetectedDefect,
		RecommendedCategory: input.RecommendedCategory,
		EstimatedSeverity:   input.EstimatedSeverity,
		ConfidenceScore:     input.ConfidenceScore,
		LowConfidence:       input.ConfidenceScore < service.LowConfidenceThreshold,
		Detections:          input.Detections,
		AIReport:            report,
		RecommendedAction:   recommendedAction,
		ModelName:           input.ModelName,
		ModelVersion:        input.ModelVersion,
		InferenceRuntime:    input.InferenceRuntime,
		InferenceLatencyMs:  input.InferenceLatencyMs,
		Status:              "ANALYZED",
		ImageData:           input.ImageData,
		CreatedAt:           now,
	}, nil
}

func (m *MySQL) ListAIInspections(ctx context.Context, user domain.User) ([]domain.AIInspection, error) {
	query := `SELECT ai.id, ai.property_id, p.name, ai.unit_id, un.unit_number, ai.submitted_by_user_id, u.full_name,
		ai.room_location, ai.detected_defect, ai.recommended_category, ai.estimated_severity, ai.confidence_score,
		ai.detections_json, ai.ai_report, ai.recommended_action, ai.model_name, ai.model_version,
		ai.inference_runtime, ai.inference_latency_ms, ai.status, ai.maintenance_request_id, ai.image_photo_id,
		COALESCE(mp.image_data, ai.draft_image_data, ''), ai.review_note, ai.created_at, ai.reviewed_at
		FROM ai_inspections ai
		JOIN properties p ON p.id = ai.property_id
		JOIN users u ON u.id = ai.submitted_by_user_id
		LEFT JOIN units un ON un.id = ai.unit_id
		LEFT JOIN maintenance_photos mp ON mp.id = ai.image_photo_id
		WHERE `
	if user.Role == domain.RoleOwner {
		query += `p.owner_user_id = ?`
	} else {
		query += `ai.submitted_by_user_id = ?`
	}
	query += ` ORDER BY ai.created_at DESC LIMIT 40`

	rows, err := m.db.QueryContext(ctx, query, user.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.AIInspection{}
	for rows.Next() {
		item, err := scanAIInspection(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (m *MySQL) ConfirmAIInspection(ctx context.Context, user domain.User, inspectionID string, input service.ConfirmAIInput, now time.Time) (domain.AIInspection, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AIInspection{}, err
	}
	defer tx.Rollback()

	var propID, submitterID, ownerID, roomLoc, defect, cat, sev, report, status string
	var unitID, draftImg sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT ai.property_id, ai.unit_id, ai.submitted_by_user_id, p.owner_user_id,
		ai.room_location, ai.detected_defect, ai.recommended_category, ai.estimated_severity, ai.ai_report,
		ai.status, ai.draft_image_data
		FROM ai_inspections ai JOIN properties p ON p.id = ai.property_id
		WHERE ai.id = ? FOR UPDATE`, inspectionID).
		Scan(&propID, &unitID, &submitterID, &ownerID, &roomLoc, &defect, &cat, &sev, &report, &status, &draftImg)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AIInspection{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AIInspection{}, err
	}
	if user.Role == domain.RoleOwner && ownerID != user.ID {
		return domain.AIInspection{}, domain.ErrForbidden
	}
	if user.Role == domain.RoleTenant && submitterID != user.ID {
		return domain.AIInspection{}, domain.ErrForbidden
	}
	if status != "ANALYZED" {
		return domain.AIInspection{}, domain.ErrConflict
	}

	if input.RoomLocation != "" {
		roomLoc = input.RoomLocation
	}
	if input.Category != "" {
		cat = input.Category
	}
	if input.Severity != "" {
		sev = input.Severity
	}
	title := input.Title
	if title == "" {
		title = fmt.Sprintf("AI Detected: %s (%s)", strings.ReplaceAll(defect, "_", " "), roomLoc)
	}
	desc := input.Description
	if desc == "" {
		desc = report
	}

	reqID, err := newUUID()
	if err != nil {
		return domain.AIInspection{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_requests
		(id, property_id, unit_id, reporter_user_id, assigned_to, room_location, category, priority, status, title, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, '', ?, ?, ?, 'OPEN', ?, ?, ?, ?)`,
		reqID, propID, unitID, submitterID, roomLoc, cat, sev, title, desc, now, now); err != nil {
		return domain.AIInspection{}, err
	}

	logID, err := newUUID()
	if err != nil {
		return domain.AIInspection{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES (?, ?, ?, '', 'OPEN', 'Created via RentSync AI Property Inspector', FALSE, ?)`,
		logID, reqID, user.ID, now); err != nil {
		return domain.AIInspection{}, err
	}

	var photoArg sql.NullString
	if draftImg.Valid && draftImg.String != "" {
		photoID, err := newUUID()
		if err != nil {
			return domain.AIInspection{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO maintenance_photos
			(id, request_id, uploaded_by_user_id, stage, caption, image_data, created_at)
			VALUES (?, ?, ?, 'BEFORE', ?, ?, ?)`,
			photoID, reqID, submitterID, "AI Inspection: "+strings.ReplaceAll(defect, "_", " "), draftImg.String, now); err != nil {
			return domain.AIInspection{}, err
		}
		photoArg = sql.NullString{String: photoID, Valid: true}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE ai_inspections
		SET status = 'TICKET_CREATED', room_location = ?, recommended_category = ?, estimated_severity = ?,
		maintenance_request_id = ?, image_photo_id = ?, draft_image_data = NULL
		WHERE id = ?`, roomLoc, cat, sev, reqID, photoArg, inspectionID); err != nil {
		return domain.AIInspection{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.AIInspection{}, err
	}

	if ownerID != user.ID {
		_ = m.CreateNotification(ctx, ownerID, "MAINTENANCE", "AI Inspection ticket created", title, now)
	}
	return m.getAIInspectionByID(ctx, inspectionID)
}

func (m *MySQL) ReviewAIInspection(ctx context.Context, user domain.User, inspectionID string, input service.ReviewAIInput, now time.Time) (domain.AIInspection, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AIInspection{}, err
	}
	defer tx.Rollback()

	var ownerID, submitterID, defect string
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, ai.submitted_by_user_id, ai.detected_defect
		FROM ai_inspections ai JOIN properties p ON p.id = ai.property_id
		WHERE ai.id = ? FOR UPDATE`, inspectionID).Scan(&ownerID, &submitterID, &defect)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AIInspection{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AIInspection{}, err
	}
	if ownerID != user.ID {
		return domain.AIInspection{}, domain.ErrForbidden
	}

	if _, err := tx.ExecContext(ctx, `UPDATE ai_inspections
		SET status = ?, review_note = ?, reviewed_by_user_id = ?, reviewed_at = ?
		WHERE id = ?`, input.Status, input.ReviewNote, user.ID, now, inspectionID); err != nil {
		return domain.AIInspection{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.AIInspection{}, err
	}

	if submitterID != user.ID {
		_ = m.CreateNotification(ctx, submitterID, "INSPECTION", "AI Inspection "+input.Status, "Owner reviewed your "+defect+" inspection.", now)
	}
	return m.getAIInspectionByID(ctx, inspectionID)
}

func (m *MySQL) getAIInspectionByID(ctx context.Context, inspectionID string) (domain.AIInspection, error) {
	row := m.db.QueryRowContext(ctx, `SELECT ai.id, ai.property_id, p.name, ai.unit_id, un.unit_number, ai.submitted_by_user_id, u.full_name,
		ai.room_location, ai.detected_defect, ai.recommended_category, ai.estimated_severity, ai.confidence_score,
		ai.detections_json, ai.ai_report, ai.recommended_action, ai.model_name, ai.model_version,
		ai.inference_runtime, ai.inference_latency_ms, ai.status, ai.maintenance_request_id, ai.image_photo_id,
		COALESCE(mp.image_data, ai.draft_image_data, ''), ai.review_note, ai.created_at, ai.reviewed_at
		FROM ai_inspections ai
		JOIN properties p ON p.id = ai.property_id
		JOIN users u ON u.id = ai.submitted_by_user_id
		LEFT JOIN units un ON un.id = ai.unit_id
		LEFT JOIN maintenance_photos mp ON mp.id = ai.image_photo_id
		WHERE ai.id = ?`, inspectionID)
	return scanAIInspection(row)
}

func scanAIInspection(row interface{ Scan(...any) error }) (domain.AIInspection, error) {
	var item domain.AIInspection
	var unitID, unitNum, reqID, photoID sql.NullString
	var reviewedAt sql.NullTime
	var detectionsRaw string
	if err := row.Scan(
		&item.ID, &item.PropertyID, &item.PropertyName, &unitID, &unitNum,
		&item.SubmittedByUserID, &item.SubmittedByName, &item.RoomLocation, &item.DetectedDefect,
		&item.RecommendedCategory, &item.EstimatedSeverity, &item.ConfidenceScore, &detectionsRaw,
		&item.AIReport, &item.RecommendedAction, &item.ModelName, &item.ModelVersion,
		&item.InferenceRuntime, &item.InferenceLatencyMs, &item.Status, &reqID, &photoID,
		&item.ImageData, &item.ReviewNote, &item.CreatedAt, &reviewedAt,
	); err != nil {
		return domain.AIInspection{}, err
	}
	if unitID.Valid {
		v := unitID.String
		item.UnitID = &v
	}
	if unitNum.Valid {
		v := unitNum.String
		item.UnitNumber = &v
	}
	if reqID.Valid {
		v := reqID.String
		item.MaintenanceRequestID = &v
	}
	if photoID.Valid {
		v := photoID.String
		item.ImagePhotoID = &v
	}
	if reviewedAt.Valid {
		t := reviewedAt.Time
		item.ReviewedAt = &t
	}
	item.LowConfidence = item.ConfidenceScore < service.LowConfidenceThreshold
	_ = json.Unmarshal([]byte(detectionsRaw), &item.Detections)
	if item.Detections == nil {
		item.Detections = []domain.AIDetection{}
	}
	return item, nil
}
