package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListTenantsForOwner(ctx context.Context, ownerID string) ([]domain.TenantRecord, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT
		u.id, u.full_name, u.email, u.phone,
		p.id, p.name,
		l.id, l.unit_id, un.unit_number,
		COALESCE(l.monthly_rent_cents, 0), l.lease_start, l.lease_end,
		COALESCE(l.move_in_status, 'UNASSIGNED'), pt.joined_at
		FROM property_tenants pt
		JOIN properties p ON p.id = pt.property_id
		JOIN users u ON u.id = pt.tenant_user_id
		LEFT JOIN leases l ON l.property_id = pt.property_id AND l.tenant_user_id = pt.tenant_user_id AND l.move_in_status != 'MOVED_OUT'
		LEFT JOIN units un ON un.id = l.unit_id
		WHERE p.owner_user_id = ?
		ORDER BY pt.joined_at DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTenantRecords(rows)
}

func (m *MySQL) ListTenantsForTenant(ctx context.Context, tenantID string) ([]domain.TenantRecord, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT
		u.id, u.full_name, u.email, u.phone,
		p.id, p.name,
		l.id, l.unit_id, un.unit_number,
		COALESCE(l.monthly_rent_cents, 0), l.lease_start, l.lease_end,
		COALESCE(l.move_in_status, 'UNASSIGNED'), pt.joined_at
		FROM property_tenants pt
		JOIN properties p ON p.id = pt.property_id
		JOIN users u ON u.id = pt.tenant_user_id
		LEFT JOIN leases l ON l.property_id = pt.property_id AND l.tenant_user_id = pt.tenant_user_id
		LEFT JOIN units un ON un.id = l.unit_id
		WHERE pt.tenant_user_id = ?
		ORDER BY pt.joined_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTenantRecords(rows)
}

func scanTenantRecords(rows *sql.Rows) ([]domain.TenantRecord, error) {
	records := []domain.TenantRecord{}
	for rows.Next() {
		var r domain.TenantRecord
		var leaseID, unitID, unitNumber sql.NullString
		var leaseStart, leaseEnd sql.NullTime
		if err := rows.Scan(
			&r.TenantID, &r.FullName, &r.Email, &r.Phone,
			&r.PropertyID, &r.PropertyName,
			&leaseID, &unitID, &unitNumber,
			&r.MonthlyRentCents, &leaseStart, &leaseEnd,
			&r.MoveInStatus, &r.JoinedAt,
		); err != nil {
			return nil, err
		}
		if leaseID.Valid {
			v := leaseID.String
			r.LeaseID = &v
		}
		if unitID.Valid {
			v := unitID.String
			r.UnitID = &v
		}
		if unitNumber.Valid {
			v := unitNumber.String
			r.UnitNumber = &v
		}
		if leaseStart.Valid {
			t := leaseStart.Time
			r.LeaseStart = &t
		}
		if leaseEnd.Valid {
			t := leaseEnd.Time
			r.LeaseEnd = &t
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (m *MySQL) RedeemInvitation(ctx context.Context, tenantID, codeHash string, now time.Time) (string, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var invID, propertyID string
	err = tx.QueryRowContext(ctx, `SELECT id, property_id FROM property_invitations
		WHERE code_hash = ? AND claimed_by_user_id IS NULL AND used_at IS NULL AND expires_at > ?
		AND (reserved_by_user_id IS NULL OR reservation_expires_at <= ?)
		FOR UPDATE`, codeHash, now, now).Scan(&invID, &propertyID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrInvalidInvitation
	}
	if err != nil {
		return "", err
	}

	res, err := tx.ExecContext(ctx, `UPDATE property_invitations
		SET claimed_by_user_id = ?, used_at = ?, reserved_by_user_id = NULL, reservation_expires_at = NULL
		WHERE id = ? AND claimed_by_user_id IS NULL AND used_at IS NULL`, tenantID, now, invID)
	if err != nil {
		return "", err
	}
	changed, err := res.RowsAffected()
	if err != nil || changed != 1 {
		return "", domain.ErrInvalidInvitation
	}

	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO property_tenants (property_id, tenant_user_id, joined_at) VALUES (?, ?, ?)`,
		propertyID, tenantID, now); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return propertyID, nil
}

func (m *MySQL) AssignTenantToUnit(ctx context.Context, ownerID string, input service.AssignTenantInput, now time.Time) (domain.Lease, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Lease{}, err
	}
	defer tx.Rollback()

	var propOwner string
	err = tx.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ? FOR UPDATE`, input.PropertyID).Scan(&propOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lease{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Lease{}, err
	}
	if propOwner != ownerID {
		return domain.Lease{}, domain.ErrForbidden
	}

	var unitStatus string
	err = tx.QueryRowContext(ctx, `SELECT status FROM units WHERE id = ? AND property_id = ? FOR UPDATE`, input.UnitID, input.PropertyID).Scan(&unitStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lease{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Lease{}, err
	}
	if unitStatus == "OCCUPIED" {
		return domain.Lease{}, domain.ErrConflict
	}

	var tenantID, tenantRole, tenantStatus string
	err = tx.QueryRowContext(ctx, `SELECT id, user_role, status FROM users WHERE email = ?`, input.TenantEmail).
		Scan(&tenantID, &tenantRole, &tenantStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lease{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Lease{}, err
	}
	if tenantRole != domain.RoleTenant || tenantStatus != domain.StatusActive {
		return domain.Lease{}, service.ErrInvalidInput
	}

	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO property_tenants (property_id, tenant_user_id, joined_at) VALUES (?, ?, ?)`,
		input.PropertyID, tenantID, now); err != nil {
		return domain.Lease{}, err
	}

	leaseID, err := newUUID()
	if err != nil {
		return domain.Lease{}, err
	}
	var leaseEnd any
	if input.LeaseEnd != nil {
		leaseEnd = input.LeaseEnd.Format("2006-01-02")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO leases
		(id, property_id, unit_id, tenant_user_id, monthly_rent_cents, lease_start, lease_end, move_in_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		leaseID, input.PropertyID, input.UnitID, tenantID, input.MonthlyRentCents,
		input.LeaseStart.Format("2006-01-02"), leaseEnd, input.MoveInStatus, now, now); err != nil {
		return domain.Lease{}, err
	}

	nextUnitStatus := "OCCUPIED"
	if input.MoveInStatus == "MOVED_OUT" {
		nextUnitStatus = "VACANT"
	}
	if _, err := tx.ExecContext(ctx, `UPDATE units SET status = ?, updated_at = ? WHERE id = ?`, nextUnitStatus, now, input.UnitID); err != nil {
		return domain.Lease{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Lease{}, err
	}
	return domain.Lease{
		ID:               leaseID,
		PropertyID:       input.PropertyID,
		UnitID:           input.UnitID,
		TenantUserID:     tenantID,
		MonthlyRentCents: input.MonthlyRentCents,
		LeaseStart:       input.LeaseStart,
		LeaseEnd:         input.LeaseEnd,
		MoveInStatus:     input.MoveInStatus,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}

func (m *MySQL) UpdateLease(ctx context.Context, ownerID, leaseID string, input service.UpdateLeaseInput, now time.Time) (domain.Lease, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Lease{}, err
	}
	defer tx.Rollback()

	var propOwner, unitID, propertyID, tenantID string
	var leaseStart time.Time
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, l.unit_id, l.property_id, l.tenant_user_id, l.lease_start
		FROM leases l JOIN properties p ON p.id = l.property_id
		WHERE l.id = ? FOR UPDATE`, leaseID).Scan(&propOwner, &unitID, &propertyID, &tenantID, &leaseStart)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lease{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Lease{}, err
	}
	if propOwner != ownerID {
		return domain.Lease{}, domain.ErrForbidden
	}

	var leaseEnd any
	if input.LeaseEnd != nil {
		leaseEnd = input.LeaseEnd.Format("2006-01-02")
	}
	if _, err := tx.ExecContext(ctx, `UPDATE leases
		SET monthly_rent_cents = ?, lease_end = ?, move_in_status = ?, updated_at = ?
		WHERE id = ?`,
		input.MonthlyRentCents, leaseEnd, input.MoveInStatus, now, leaseID); err != nil {
		return domain.Lease{}, err
	}

	nextUnitStatus := "OCCUPIED"
	if input.MoveInStatus == "MOVED_OUT" {
		nextUnitStatus = "VACANT"
	}
	if _, err := tx.ExecContext(ctx, `UPDATE units SET status = ?, updated_at = ? WHERE id = ?`, nextUnitStatus, now, unitID); err != nil {
		return domain.Lease{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Lease{}, err
	}
	return domain.Lease{
		ID:               leaseID,
		PropertyID:       propertyID,
		UnitID:           unitID,
		TenantUserID:     tenantID,
		MonthlyRentCents: input.MonthlyRentCents,
		LeaseStart:       leaseStart,
		LeaseEnd:         input.LeaseEnd,
		MoveInStatus:     input.MoveInStatus,
		UpdatedAt:        now,
	}, nil
}
