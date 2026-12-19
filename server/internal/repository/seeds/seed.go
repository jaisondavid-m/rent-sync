package seeds

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

const (
	Owner1ID      = "11111111-1111-4111-8111-111111111101"
	Owner2ID      = "11111111-1111-4111-8111-111111111102"
	TenantDemoID  = "22222222-2222-4222-8222-222222222201"
	Contractor1ID = "cccccccc-cccc-4ccc-8ccc-ccccccccccc1"
	Contractor2ID = "cccccccc-cccc-4ccc-8ccc-ccccccccccc2"
	Contractor3ID = "cccccccc-cccc-4ccc-8ccc-ccccccccccc3"
	Contractor4ID = "cccccccc-cccc-4ccc-8ccc-ccccccccccc4"

	PropWillowID  = "33333333-3333-4333-8333-333333333301"
	PropOakwoodID = "33333333-3333-4333-8333-333333333302"
	PropCedarID   = "33333333-3333-4333-8333-333333333303"
)

// Run executes the deterministic, idempotent demo seed inside a transaction.
// When reset is true, only deterministic demo records are removed before re-seeding.
func Run(ctx context.Context, db *sql.DB, reset bool) error {
	if reset {
		if err := ResetDemoData(ctx, db); err != nil {
			return fmt.Errorf("reset demo data: %w", err)
		}
		log.Println("Cleared existing demo records (non-demo records preserved).")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()

	if err := seedUsers(ctx, tx, now); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}
	if err := seedPropertiesAndUnits(ctx, tx, now); err != nil {
		return fmt.Errorf("seed properties and units: %w", err)
	}
	if err := seedTenantsAndLeases(ctx, tx, now); err != nil {
		return fmt.Errorf("seed tenants and leases: %w", err)
	}
	if err := seedPayments(ctx, tx, now); err != nil {
		return fmt.Errorf("seed payments: %w", err)
	}
	if err := seedMaintenanceAndVendors(ctx, tx, now); err != nil {
		return fmt.Errorf("seed maintenance and vendors: %w", err)
	}
	if err := seedInspections(ctx, tx, now); err != nil {
		return fmt.Errorf("seed inspections: %w", err)
	}
	if err := seedNotifications(ctx, tx, now); err != nil {
		return fmt.Errorf("seed notifications: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	log.Println("Realistic RentSync demo portfolio seeded successfully (3 properties, 7 floors, 20 units, 14 tenants, 4 contractors).")
	return nil
}

// ResetDemoData removes only deterministic demo-prefixed records in dependency order,
// preserving all non-demo user data without disabling foreign keys.
func ResetDemoData(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := []string{
		`DELETE FROM ai_inspections WHERE property_id LIKE '33333333-3333-4333-8333-%'`,
		`DELETE FROM ticket_comments WHERE id LIKE '77777777-7777-4777-8777-%'`,
		`DELETE FROM maintenance_photos WHERE id LIKE 'bbbbbbbb-bbbb-4bbb-8bbb-%'`,
		`DELETE FROM maintenance_quotations WHERE id LIKE 'aaaaaaaa-aaaa-4aaa-8aaa-%'`,
		`DELETE FROM notifications WHERE id LIKE '99999999-9999-4999-8999-%'`,
		`DELETE FROM inspection_items WHERE id LIKE '88888888-8888-4888-8888-%'`,
		`DELETE FROM inspections WHERE id LIKE '88888888-8888-4888-8888-%'`,
		`DELETE FROM maintenance_audit_logs WHERE id LIKE '77777777-7777-4777-8777-%'`,
		`DELETE FROM maintenance_requests WHERE id LIKE '77777777-7777-4777-8777-%'`,
		`DELETE FROM rent_payments WHERE id LIKE '66666666-6666-4666-8666-%'`,
		`DELETE FROM leases WHERE id LIKE '55555555-5555-4555-8555-%'`,
		`DELETE FROM property_tenants WHERE property_id LIKE '33333333-3333-4333-8333-%'`,
		`DELETE FROM units WHERE id LIKE '44444444-4444-4444-8444-%'`,
		`DELETE FROM properties WHERE id LIKE '33333333-3333-4333-8333-%'`,
	}
	for _, q := range queries {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit()
}
