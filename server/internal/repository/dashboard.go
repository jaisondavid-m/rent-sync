package repository

import (
	"context"

	"server/internal/domain"
	"server/internal/service"
)

func (m *MySQL) GetOwnerDashboard(ctx context.Context, ownerID string) (domain.OwnerDashboard, error) {
	props, err := m.ListPropertiesForUser(ctx, ownerID, domain.RoleOwner)
	if err != nil {
		return domain.OwnerDashboard{}, err
	}

	dash := domain.OwnerDashboard{
		TotalProperties: len(props),
		Properties:      props,
		RecentActivity:  []domain.ActivityItem{},
	}
	for _, p := range props {
		dash.TotalUnits += p.TotalUnits
		dash.OccupiedUnits += p.OccupiedUnits
		dash.VacantUnits += p.VacantUnits
		dash.MonthlyExpectedCents += p.MonthlyExpectedCents
	}
	if dash.TotalUnits > 0 {
		dash.OccupancyRate = (dash.OccupiedUnits * 100) / dash.TotalUnits
	}

	if err := m.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(rp.paid_cents), 0),
		COALESCE(SUM(CASE WHEN rp.expected_cents > rp.paid_cents THEN rp.expected_cents - rp.paid_cents ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN rp.status = 'OVERDUE' AND rp.expected_cents > rp.paid_cents THEN rp.expected_cents - rp.paid_cents ELSE 0 END), 0)
		FROM rent_payments rp JOIN properties p ON p.id = rp.property_id
		WHERE p.owner_user_id = ?`, ownerID).
		Scan(&dash.CollectedCents, &dash.OutstandingCents, &dash.OverdueCents); err != nil {
		return domain.OwnerDashboard{}, err
	}

	if err := m.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN mr.status IN ('OPEN', 'IN_PROGRESS') THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN mr.status IN ('OPEN', 'IN_PROGRESS') AND mr.priority = 'URGENT' THEN 1 ELSE 0 END), 0)
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE p.owner_user_id = ?`, ownerID).
		Scan(&dash.OpenMaintenanceCount, &dash.UrgentMaintenance); err != nil {
		return domain.OwnerDashboard{}, err
	}

	rows, err := m.db.QueryContext(ctx, `SELECT 'MAINTENANCE', mr.title, CONCAT(p.name, ' · ', mr.status), mr.updated_at
		FROM maintenance_requests mr JOIN properties p ON p.id = mr.property_id
		WHERE p.owner_user_id = ?
		ORDER BY mr.updated_at DESC LIMIT 6`, ownerID)
	if err != nil {
		return domain.OwnerDashboard{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.ActivityItem
		if err := rows.Scan(&item.Type, &item.Title, &item.Detail, &item.Timestamp); err != nil {
			return domain.OwnerDashboard{}, err
		}
		dash.RecentActivity = append(dash.RecentActivity, item)
	}
	return dash, rows.Err()
}

func (m *MySQL) GetTenantDashboard(ctx context.Context, tenantID string) (domain.TenantDashboard, error) {
	leases, err := m.ListTenantsForTenant(ctx, tenantID)
	if err != nil {
		return domain.TenantDashboard{}, err
	}
	payments, err := m.ListPayments(ctx, tenantID, domain.RoleTenant, service.PaymentFilter{})
	if err != nil {
		return domain.TenantDashboard{}, err
	}
	maint, err := m.ListMaintenance(ctx, tenantID, domain.RoleTenant, service.MaintenanceFilter{})
	if err != nil {
		return domain.TenantDashboard{}, err
	}

	dash := domain.TenantDashboard{
		Leases:            leases,
		RecentPayments:    payments,
		RecentMaintenance: maint,
	}
	for _, p := range payments {
		if p.ExpectedCents > p.PaidCents {
			diff := p.ExpectedCents - p.PaidCents
			dash.RentDueCents += diff
			if p.Status == "OVERDUE" {
				dash.OverdueCents += diff
			}
		}
	}
	for _, mr := range maint {
		if mr.Status == "OPEN" || mr.Status == "IN_PROGRESS" {
			dash.OpenMaintenanceCount++
		}
	}
	if len(dash.RecentPayments) > 5 {
		dash.RecentPayments = dash.RecentPayments[:5]
	}
	if len(dash.RecentMaintenance) > 5 {
		dash.RecentMaintenance = dash.RecentMaintenance[:5]
	}
	return dash, nil
}
