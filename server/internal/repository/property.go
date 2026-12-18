package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) ListPropertiesForUser(ctx context.Context, userID, role string) ([]domain.Property, error) {
	query := `SELECT p.id, p.owner_user_id, p.name, p.address, p.property_type, p.floors, p.description, p.created_at, p.updated_at,
		COUNT(u.id) AS total_units,
		COALESCE(SUM(CASE WHEN u.status = 'OCCUPIED' THEN 1 ELSE 0 END), 0) AS occupied_units,
		COALESCE(SUM(CASE WHEN u.status = 'VACANT' THEN 1 ELSE 0 END), 0) AS vacant_units,
		COALESCE(SUM(u.monthly_rent_cents), 0) AS monthly_expected_cents
		FROM properties p
		LEFT JOIN units u ON u.property_id = p.id
		WHERE p.owner_user_id = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC`
	if role == domain.RoleTenant {
		query = `SELECT p.id, p.owner_user_id, p.name, p.address, p.property_type, p.floors, p.description, p.created_at, p.updated_at,
			COUNT(u.id) AS total_units,
			COALESCE(SUM(CASE WHEN u.status = 'OCCUPIED' THEN 1 ELSE 0 END), 0) AS occupied_units,
			COALESCE(SUM(CASE WHEN u.status = 'VACANT' THEN 1 ELSE 0 END), 0) AS vacant_units,
			COALESCE(SUM(u.monthly_rent_cents), 0) AS monthly_expected_cents
			FROM properties p
			JOIN property_tenants pt ON pt.property_id = p.id AND pt.tenant_user_id = ?
			LEFT JOIN units u ON u.property_id = p.id
			GROUP BY p.id
			ORDER BY p.created_at DESC`
	}

	rows, err := m.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	properties := []domain.Property{}
	for rows.Next() {
		var p domain.Property
		if err := rows.Scan(
			&p.ID, &p.OwnerUserID, &p.Name, &p.Address, &p.PropertyType, &p.Floors, &p.Description,
			&p.CreatedAt, &p.UpdatedAt, &p.TotalUnits, &p.OccupiedUnits, &p.VacantUnits, &p.MonthlyExpectedCents,
		); err != nil {
			return nil, err
		}
		properties = append(properties, p)
	}
	return properties, rows.Err()
}

func (m *MySQL) CreatePropertyWithUnits(ctx context.Context, ownerID string, input service.CreatePropertyInput, now time.Time) (domain.Property, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Property{}, err
	}
	defer tx.Rollback()

	id, err := newUUID()
	if err != nil {
		return domain.Property{}, err
	}

	res, err := tx.ExecContext(ctx, `INSERT INTO properties
		(id, owner_user_id, name, address, property_type, floors, description, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ? FROM users WHERE id = ? AND user_role = ? AND status = ?`,
		id, ownerID, input.Name, input.Address, input.PropertyType, input.Floors, input.Description, now, now,
		ownerID, domain.RoleOwner, domain.StatusActive)
	if err != nil {
		return domain.Property{}, err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return domain.Property{}, err
	}
	if changed != 1 {
		return domain.Property{}, domain.ErrForbidden
	}

	totalUnits := 0
	for floor := 1; floor <= input.Floors; floor++ {
		for idx := 1; idx <= input.UnitsPerFloor; idx++ {
			unitID, err := newUUID()
			if err != nil {
				return domain.Property{}, err
			}
			unitNumber := fmt.Sprintf("%d%02d", floor, idx)
			if _, err := tx.ExecContext(ctx, `INSERT INTO units
				(id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at)
				VALUES (?, ?, ?, ?, 1, 1.0, ?, 'VACANT', ?, ?)`,
				unitID, id, unitNumber, floor, input.DefaultRentCents, now, now); err != nil {
				return domain.Property{}, err
			}
			totalUnits++
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.Property{}, err
	}

	return domain.Property{
		ID:                   id,
		OwnerUserID:          ownerID,
		Name:                 input.Name,
		Address:              input.Address,
		PropertyType:         input.PropertyType,
		Floors:               input.Floors,
		Description:          input.Description,
		TotalUnits:           totalUnits,
		OccupiedUnits:        0,
		VacantUnits:          totalUnits,
		MonthlyExpectedCents: int64(totalUnits) * input.DefaultRentCents,
		CreatedAt:            now,
		UpdatedAt:            now,
	}, nil
}

func (m *MySQL) GetPropertyDetailForUser(ctx context.Context, propertyID, userID, role string) (domain.PropertyDetail, error) {
	var p domain.Property
	err := m.db.QueryRowContext(ctx, `SELECT id, owner_user_id, name, address, property_type, floors, description, created_at, updated_at
		FROM properties WHERE id = ?`, propertyID).
		Scan(&p.ID, &p.OwnerUserID, &p.Name, &p.Address, &p.PropertyType, &p.Floors, &p.Description, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.PropertyDetail{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.PropertyDetail{}, err
	}

	if role == domain.RoleOwner {
		if p.OwnerUserID != userID {
			return domain.PropertyDetail{}, domain.ErrForbidden
		}
	} else {
		var linked int
		err := m.db.QueryRowContext(ctx, `SELECT 1 FROM property_tenants WHERE property_id = ? AND tenant_user_id = ? LIMIT 1`,
			propertyID, userID).Scan(&linked)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.PropertyDetail{}, domain.ErrForbidden
		}
		if err != nil {
			return domain.PropertyDetail{}, err
		}
	}

	rows, err := m.db.QueryContext(ctx, `SELECT id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at
		FROM units WHERE property_id = ? ORDER BY floor_number ASC, unit_number ASC`, propertyID)
	if err != nil {
		return domain.PropertyDetail{}, err
	}
	defer rows.Close()

	units := []domain.Unit{}
	for rows.Next() {
		var u domain.Unit
		if err := rows.Scan(&u.ID, &u.PropertyID, &u.UnitNumber, &u.FloorNumber, &u.Bedrooms, &u.Bathrooms, &u.MonthlyRentCents, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return domain.PropertyDetail{}, err
		}
		p.TotalUnits++
		if u.Status == "OCCUPIED" {
			p.OccupiedUnits++
		} else if u.Status == "VACANT" {
			p.VacantUnits++
		}
		p.MonthlyExpectedCents += u.MonthlyRentCents
		units = append(units, u)
	}
	if err := rows.Err(); err != nil {
		return domain.PropertyDetail{}, err
	}
	return domain.PropertyDetail{Property: p, Units: units}, nil
}

func (m *MySQL) UpdateProperty(ctx context.Context, ownerID, propertyID string, input service.UpdatePropertyInput, now time.Time) (domain.Property, error) {
	var existingOwner string
	err := m.db.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ?`, propertyID).Scan(&existingOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Property{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Property{}, err
	}
	if existingOwner != ownerID {
		return domain.Property{}, domain.ErrForbidden
	}

	if _, err := m.db.ExecContext(ctx, `UPDATE properties
		SET name = ?, address = ?, property_type = ?, floors = ?, description = ?, updated_at = ?
		WHERE id = ? AND owner_user_id = ?`,
		input.Name, input.Address, input.PropertyType, input.Floors, input.Description, now, propertyID, ownerID); err != nil {
		return domain.Property{}, err
	}
	detail, err := m.GetPropertyDetailForUser(ctx, propertyID, ownerID, domain.RoleOwner)
	if err != nil {
		return domain.Property{}, err
	}
	return detail.Property, nil
}

func (m *MySQL) DeleteProperty(ctx context.Context, ownerID, propertyID string) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existingOwner string
	err = tx.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ? FOR UPDATE`, propertyID).Scan(&existingOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if existingOwner != ownerID {
		return domain.ErrForbidden
	}

	var occupiedCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM units WHERE property_id = ? AND status = 'OCCUPIED'`, propertyID).Scan(&occupiedCount); err != nil {
		return err
	}
	if occupiedCount > 0 {
		return domain.ErrConflict
	}
	var tenantCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM property_tenants WHERE property_id = ?`, propertyID).Scan(&tenantCount); err != nil {
		return err
	}
	if tenantCount > 0 {
		return domain.ErrConflict
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_tokens WHERE invitation_id IN (SELECT id FROM property_invitations WHERE property_id = ?)`, propertyID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM property_invitations WHERE property_id = ?`, propertyID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM properties WHERE id = ? AND owner_user_id = ?`, propertyID, ownerID); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) CreateUnit(ctx context.Context, ownerID, propertyID string, input service.UnitInput, now time.Time) (domain.Unit, error) {
	var existingOwner string
	err := m.db.QueryRowContext(ctx, `SELECT owner_user_id FROM properties WHERE id = ?`, propertyID).Scan(&existingOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Unit{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Unit{}, err
	}
	if existingOwner != ownerID {
		return domain.Unit{}, domain.ErrForbidden
	}

	id, err := newUUID()
	if err != nil {
		return domain.Unit{}, err
	}
	_, err = m.db.ExecContext(ctx, `INSERT INTO units
		(id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, propertyID, input.UnitNumber, input.FloorNumber, input.Bedrooms, input.Bathrooms, input.MonthlyRentCents, input.Status, now, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return domain.Unit{}, domain.ErrConflict
		}
		return domain.Unit{}, err
	}
	return domain.Unit{
		ID:               id,
		PropertyID:       propertyID,
		UnitNumber:       input.UnitNumber,
		FloorNumber:      input.FloorNumber,
		Bedrooms:         input.Bedrooms,
		Bathrooms:        input.Bathrooms,
		MonthlyRentCents: input.MonthlyRentCents,
		Status:           input.Status,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}

func (m *MySQL) UpdateUnit(ctx context.Context, ownerID, propertyID, unitID string, input service.UnitInput, now time.Time) (domain.Unit, error) {
	var existingOwner string
	err := m.db.QueryRowContext(ctx, `SELECT p.owner_user_id FROM units u JOIN properties p ON p.id = u.property_id
		WHERE u.id = ? AND u.property_id = ?`, unitID, propertyID).Scan(&existingOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Unit{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Unit{}, err
	}
	if existingOwner != ownerID {
		return domain.Unit{}, domain.ErrForbidden
	}

	_, err = m.db.ExecContext(ctx, `UPDATE units
		SET unit_number = ?, floor_number = ?, bedrooms = ?, bathrooms = ?, monthly_rent_cents = ?, status = ?, updated_at = ?
		WHERE id = ? AND property_id = ?`,
		input.UnitNumber, input.FloorNumber, input.Bedrooms, input.Bathrooms, input.MonthlyRentCents, input.Status, now, unitID, propertyID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return domain.Unit{}, domain.ErrConflict
		}
		return domain.Unit{}, err
	}
	var u domain.Unit
	err = m.db.QueryRowContext(ctx, `SELECT id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at
		FROM units WHERE id = ?`, unitID).
		Scan(&u.ID, &u.PropertyID, &u.UnitNumber, &u.FloorNumber, &u.Bedrooms, &u.Bathrooms, &u.MonthlyRentCents, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (m *MySQL) DeleteUnit(ctx context.Context, ownerID, propertyID, unitID string) error {
	var existingOwner, status string
	err := m.db.QueryRowContext(ctx, `SELECT p.owner_user_id, u.status FROM units u JOIN properties p ON p.id = u.property_id
		WHERE u.id = ? AND u.property_id = ?`, unitID, propertyID).Scan(&existingOwner, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if existingOwner != ownerID {
		return domain.ErrForbidden
	}
	if status == "OCCUPIED" {
		return domain.ErrConflict
	}
	_, err = m.db.ExecContext(ctx, `DELETE FROM units WHERE id = ? AND property_id = ?`, unitID, propertyID)
	return err
}
