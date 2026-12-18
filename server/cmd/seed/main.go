package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"

	"server/internal/config"
	"server/internal/domain"
	"server/internal/repository"
)

type demoUser struct {
	ID       string
	FullName string
	Email    string
	Phone    string
	Password string
	Role     string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Environment != "development" {
		return errors.New("demo seed command is only allowed when APP_ENV=development")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	store, err := repository.OpenMySQL(ctx, cfg.MySQLDSN, false)
	if err != nil {
		return err
	}
	defer store.Close()

	db := store.DB()
	now := time.Now().UTC()

	ownerID := "11111111-1111-4111-8111-111111111101"
	tenant1ID := "22222222-2222-4222-8222-222222222201"
	tenant2ID := "22222222-2222-4222-8222-222222222202"

	users := []demoUser{
		{ID: ownerID, FullName: "Jordan Vance (Propcare NW)", Email: "owner@rentsync.demo", Phone: "+1 206-555-0140", Password: "DemoOwner2026!", Role: domain.RoleOwner},
		{ID: tenant1ID, FullName: "Maya Lin", Email: "tenant@rentsync.demo", Phone: "+1 206-555-0182", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: tenant2ID, FullName: "Marcus Rivera", Email: "tenant2@rentsync.demo", Phone: "+1 206-555-0195", Password: "DemoTenant2026!", Role: domain.RoleTenant},
	}
	for _, u := range users {
		if err := upsertDemoUser(ctx, db, u, now); err != nil {
			return fmt.Errorf("seed user %s: %w", u.Email, err)
		}
	}

	prop1ID := "33333333-3333-4333-8333-333333333301"
	prop2ID := "33333333-3333-4333-8333-333333333302"

	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO properties
		(id, owner_user_id, name, address, property_type, floors, description, created_at, updated_at)
		VALUES
		(?, ?, 'Alderwood Commons', '420 Cedar Way, Seattle, WA 98101', 'APARTMENT', 3, '3-story mixed residential building managed with Propcare NW.', ?, ?),
		(?, ?, 'Cedar Ridge Townhomes', '1188 Birch Ave N, Seattle, WA 98109', 'TOWNHOUSE', 2, '2-story modern townhome complex near Lake Union.', ?, ?)`,
		prop1ID, ownerID, now, now, prop2ID, ownerID, now, now); err != nil {
		return err
	}

	// Seed units for Alderwood Commons (3 floors, 3 units per floor = 9 units)
	unitSeeds := []struct {
		id, propID, num, status string
		floor, beds             int
		baths                   float64
		rentCents               int64
	}{
		{"44444444-4444-4444-8444-444444444101", prop1ID, "101", "OCCUPIED", 1, 1, 1.0, 185000},
		{"44444444-4444-4444-8444-444444444102", prop1ID, "102", "OCCUPIED", 1, 2, 1.5, 225000},
		{"44444444-4444-4444-8444-444444444103", prop1ID, "103", "VACANT", 1, 1, 1.0, 180000},
		{"44444444-4444-4444-8444-444444444201", prop1ID, "201", "OCCUPIED", 2, 2, 2.0, 240000},
		{"44444444-4444-4444-8444-444444444202", prop1ID, "202", "VACANT", 2, 2, 1.5, 230000},
		{"44444444-4444-4444-8444-444444444203", prop1ID, "203", "MAINTENANCE", 2, 1, 1.0, 190000},
		{"44444444-4444-4444-8444-444444444301", prop1ID, "301", "OCCUPIED", 3, 2, 2.0, 255000},
		{"44444444-4444-4444-8444-444444444302", prop1ID, "302", "VACANT", 3, 2, 2.0, 255000},
		{"44444444-4444-4444-8444-444444444303", prop1ID, "303", "OCCUPIED", 3, 3, 2.5, 310000},
		{"44444444-4444-4444-8444-444444444401", prop2ID, "A", "OCCUPIED", 1, 3, 2.5, 340000},
		{"44444444-4444-4444-8444-444444444402", prop2ID, "B", "VACANT", 2, 3, 2.5, 340000},
	}
	for _, u := range unitSeeds {
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO units
			(id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.id, u.propID, u.num, u.floor, u.beds, u.baths, u.rentCents, u.status, now, now); err != nil {
			return err
		}
	}

	// Link tenants & leases
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO property_tenants (property_id, tenant_user_id, joined_at)
		VALUES (?, ?, ?), (?, ?, ?)`, prop1ID, tenant1ID, now, prop1ID, tenant2ID, now); err != nil {
		return err
	}

	lease1ID := "55555555-5555-4555-8555-555555555501"
	lease2ID := "55555555-5555-4555-8555-555555555502"
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO leases
		(id, property_id, unit_id, tenant_user_id, monthly_rent_cents, lease_start, move_in_status, created_at, updated_at)
		VALUES
		(?, ?, '44444444-4444-4444-8444-444444444201', ?, 240000, '2026-06-01', 'ACTIVE', ?, ?),
		(?, ?, '44444444-4444-4444-8444-444444444102', ?, 225000, '2026-08-01', 'ACTIVE', ?, ?)`,
		lease1ID, prop1ID, tenant1ID, now, now,
		lease2ID, prop1ID, tenant2ID, now, now); err != nil {
		return err
	}

	// Seed rent payments
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO rent_payments
		(id, lease_id, property_id, unit_id, tenant_user_id, billing_period, due_date, expected_cents, paid_cents, status, payment_method, reference_code, paid_at, created_at, updated_at)
		VALUES
		('66666666-6666-4666-8666-666666666601', ?, ?, '44444444-4444-4444-8444-444444444201', ?, '2026-11', '2026-11-01', 240000, 240000, 'PAID', 'ACH', 'ACH-202611-201', ?, ?, ?),
		('66666666-6666-4666-8666-666666666602', ?, ?, '44444444-4444-4444-8444-444444444201', ?, '2026-12', '2026-12-01', 240000, 0, 'DUE', '', '', NULL, ?, ?),
		('66666666-6666-4666-8666-666666666603', ?, ?, '44444444-4444-4444-8444-444444444102', ?, '2026-12', '2026-12-01', 225000, 0, 'OVERDUE', '', '', NULL, ?, ?)`,
		lease1ID, prop1ID, tenant1ID, now, now, now,
		lease1ID, prop1ID, tenant1ID, now, now,
		lease2ID, prop1ID, tenant2ID, now, now); err != nil {
		return err
	}

	// Seed maintenance requests connected to 3D twin units
	req1ID := "77777777-7777-4777-8777-777777777701"
	req2ID := "77777777-7777-4777-8777-777777777702"
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO maintenance_requests
		(id, property_id, unit_id, reporter_user_id, assigned_to, room_location, category, priority, status, title, description, created_at, updated_at)
		VALUES
		(?, ?, '44444444-4444-4444-8444-444444444201', ?, 'Propcare Plumbing Team', 'Kitchen', 'PLUMBING', 'HIGH', 'IN_PROGRESS', 'Under-sink P-trap slow leak', 'Water pooling under kitchen cabinet after dishwasher cycle.', ?, ?),
		(?, ?, '44444444-4444-4444-8444-444444444102', ?, '', 'HVAC / Utility', 'HVAC', 'URGENT', 'OPEN', 'Heat pump blowing cool air', 'Thermostat set to 70F but unit stays at 61F.', ?, ?)`,
		req1ID, prop1ID, tenant1ID, now, now,
		req2ID, prop1ID, tenant2ID, now, now); err != nil {
		return err
	}

	// Seed inspection
	insID := "88888888-8888-4888-8888-888888888801"
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO inspections
		(id, property_id, unit_id, inspector_user_id, overall_rating, health_score, notes, inspected_at, created_at)
		VALUES (?, ?, '44444444-4444-4444-8444-444444444201', ?, 'FAIR', 80, 'Quarterly Propcare NW walkthrough.', ?, ?)`,
		insID, prop1ID, ownerID, now, now); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO inspection_items
		(id, inspection_id, room_area, rating, notes, defect_detected)
		VALUES
		('88888888-8888-4888-8888-888888888901', ?, 'Kitchen', 'NEEDS_REPAIR', 'Under-sink moisture observed', TRUE),
		('88888888-8888-4888-8888-888888888902', ?, 'Bathroom', 'GOOD', 'No leaks, fan operational', FALSE),
		('88888888-8888-4888-8888-888888888903', ?, 'Living Room', 'GOOD', 'Windows and flooring in good condition', FALSE)`,
		insID, insID, insID); err != nil {
		return err
	}

	// Seed notifications
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO notifications
		(id, user_id, kind, title, body, is_read, created_at)
		VALUES
		('99999999-9999-4999-8999-999999999901', ?, 'MAINTENANCE', 'Urgent HVAC request in Unit 102', 'Marcus Rivera reported: Heat pump blowing cool air', FALSE, ?),
		('99999999-9999-4999-8999-999999999902', ?, 'PAYMENT', 'December rent statement ready', '2026-12 rent ($2,400) is due 2026-12-01', FALSE, ?)`,
		ownerID, now, tenant1ID, now); err != nil {
		return err
	}

	log.Println("Demo portfolio seeded successfully:")
	log.Println("  Owner : owner@rentsync.demo  / DemoOwner2026!")
	log.Println("  Tenant: tenant@rentsync.demo / DemoTenant2026! (Unit 201, Alderwood Commons)")
	log.Println("  Tenant: tenant2@rentsync.demo / DemoTenant2026! (Unit 102, Alderwood Commons)")
	return nil
}

func upsertDemoUser(ctx context.Context, db *sql.DB, u demoUser, now time.Time) error {
	var existingID string
	err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, u.Email).Scan(&existingID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users
		(id, full_name, email, phone, password_hash, user_role, status, email_verified_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.FullName, u.Email, u.Phone, string(hash), u.Role, domain.StatusActive, now, now)
	return err
}
