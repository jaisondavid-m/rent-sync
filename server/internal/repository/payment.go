package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListPayments(ctx context.Context, userID, role string, filter service.PaymentFilter) ([]domain.RentPayment, error) {
	var where []string
	var args []any

	if role == domain.RoleOwner {
		where = append(where, "p.owner_user_id = ?")
		args = append(args, userID)
	} else {
		where = append(where, "rp.tenant_user_id = ?")
		args = append(args, userID)
	}
	if filter.PropertyID != "" {
		where = append(where, "rp.property_id = ?")
		args = append(args, filter.PropertyID)
	}
	if filter.Status != "" {
		where = append(where, "rp.status = ?")
		args = append(args, filter.Status)
	}

	query := `SELECT rp.id, rp.lease_id, rp.property_id, p.name, rp.unit_id, un.unit_number,
		rp.tenant_user_id, u.full_name, rp.billing_period, rp.due_date, rp.expected_cents, rp.paid_cents,
		rp.status, rp.payment_method, rp.reference_code, rp.notes, rp.paid_at, rp.created_at, rp.updated_at
		FROM rent_payments rp
		JOIN properties p ON p.id = rp.property_id
		JOIN units un ON un.id = rp.unit_id
		JOIN users u ON u.id = rp.tenant_user_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY rp.due_date DESC, rp.created_at DESC`

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.RentPayment{}
	for rows.Next() {
		var rp domain.RentPayment
		var paidAt sql.NullTime
		if err := rows.Scan(
			&rp.ID, &rp.LeaseID, &rp.PropertyID, &rp.PropertyName, &rp.UnitID, &rp.UnitNumber,
			&rp.TenantUserID, &rp.TenantName, &rp.BillingPeriod, &rp.DueDate, &rp.ExpectedCents, &rp.PaidCents,
			&rp.Status, &rp.PaymentMethod, &rp.ReferenceCode, &rp.Notes, &paidAt, &rp.CreatedAt, &rp.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			rp.PaidAt = &t
		}
		list = append(list, rp)
	}
	return list, rows.Err()
}

func (m *MySQL) CreatePaymentCharge(ctx context.Context, ownerID string, input service.CreatePaymentInput, now time.Time) (domain.RentPayment, error) {
	var propOwner, propID, unitID, tenantID string
	err := m.db.QueryRowContext(ctx, `SELECT p.owner_user_id, l.property_id, l.unit_id, l.tenant_user_id
		FROM leases l JOIN properties p ON p.id = l.property_id
		WHERE l.id = ?`, input.LeaseID).Scan(&propOwner, &propID, &unitID, &tenantID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RentPayment{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.RentPayment{}, err
	}
	if propOwner != ownerID {
		return domain.RentPayment{}, domain.ErrForbidden
	}

	id, err := newUUID()
	if err != nil {
		return domain.RentPayment{}, err
	}
	status := service.ComputePaymentStatus(input.ExpectedCents, 0, input.DueDate, now, "")
	_, err = m.db.ExecContext(ctx, `INSERT INTO rent_payments
		(id, lease_id, property_id, unit_id, tenant_user_id, billing_period, due_date, expected_cents, paid_cents, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		id, input.LeaseID, propID, unitID, tenantID, input.BillingPeriod, input.DueDate.Format("2006-01-02"), input.ExpectedCents, status, now, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return domain.RentPayment{}, domain.ErrConflict
		}
		return domain.RentPayment{}, err
	}
	return domain.RentPayment{
		ID:            id,
		LeaseID:       input.LeaseID,
		PropertyID:    propID,
		UnitID:        unitID,
		TenantUserID:  tenantID,
		BillingPeriod: input.BillingPeriod,
		DueDate:       input.DueDate,
		ExpectedCents: input.ExpectedCents,
		PaidCents:     0,
		Status:        status,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (m *MySQL) RecordPayment(ctx context.Context, ownerID, paymentID string, input service.RecordPaymentInput, now time.Time) (domain.RentPayment, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.RentPayment{}, err
	}
	defer tx.Rollback()

	var propOwner string
	var expectedCents int64
	var dueDate time.Time
	err = tx.QueryRowContext(ctx, `SELECT p.owner_user_id, rp.expected_cents, rp.due_date
		FROM rent_payments rp JOIN properties p ON p.id = rp.property_id
		WHERE rp.id = ? FOR UPDATE`, paymentID).Scan(&propOwner, &expectedCents, &dueDate)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RentPayment{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.RentPayment{}, err
	}
	if propOwner != ownerID {
		return domain.RentPayment{}, domain.ErrForbidden
	}

	nextStatus := service.ComputePaymentStatus(expectedCents, input.PaidCents, dueDate, now, input.Status)
	var paidAt any
	if input.PaidCents > 0 {
		paidAt = now
	}
	if _, err := tx.ExecContext(ctx, `UPDATE rent_payments
		SET paid_cents = ?, status = ?, payment_method = ?, reference_code = ?, notes = ?, paid_at = ?, updated_at = ?
		WHERE id = ?`,
		input.PaidCents, nextStatus, input.PaymentMethod, input.ReferenceCode, input.Notes, paidAt, now, paymentID); err != nil {
		return domain.RentPayment{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.RentPayment{}, err
	}

	var rp domain.RentPayment
	var paidAtOut sql.NullTime
	err = m.db.QueryRowContext(ctx, `SELECT rp.id, rp.lease_id, rp.property_id, p.name, rp.unit_id, un.unit_number,
		rp.tenant_user_id, u.full_name, rp.billing_period, rp.due_date, rp.expected_cents, rp.paid_cents,
		rp.status, rp.payment_method, rp.reference_code, rp.notes, rp.paid_at, rp.created_at, rp.updated_at
		FROM rent_payments rp
		JOIN properties p ON p.id = rp.property_id
		JOIN units un ON un.id = rp.unit_id
		JOIN users u ON u.id = rp.tenant_user_id
		WHERE rp.id = ?`, paymentID).Scan(
		&rp.ID, &rp.LeaseID, &rp.PropertyID, &rp.PropertyName, &rp.UnitID, &rp.UnitNumber,
		&rp.TenantUserID, &rp.TenantName, &rp.BillingPeriod, &rp.DueDate, &rp.ExpectedCents, &rp.PaidCents,
		&rp.Status, &rp.PaymentMethod, &rp.ReferenceCode, &rp.Notes, &paidAtOut, &rp.CreatedAt, &rp.UpdatedAt,
	)
	if paidAtOut.Valid {
		t := paidAtOut.Time
		rp.PaidAt = &t
	}
	if err == nil && rp.TenantUserID != "" {
		_ = m.CreateNotification(ctx, rp.TenantUserID, "PAYMENT", "Payment recorded ("+nextStatus+")", "Reference: "+input.ReferenceCode, now)
	}
	return rp, err
}
