package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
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
	reset := flag.Bool("reset", false, "Reset only demo records before re-seeding")
	flag.Parse()
	if err := run(*reset); err != nil {
		log.Fatal(err)
	}
}

func run(reset bool) error {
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
	if reset {
		if err := resetDemoData(ctx, db); err != nil {
			return fmt.Errorf("reset demo data: %w", err)
		}
		log.Println("Cleared existing demo records (non-demo records preserved).")
	}

	now := time.Now().UTC()
	prevMonth := now.AddDate(0, -1, 0)
	currPeriod := now.Format("2006-01")
	prevPeriod := prevMonth.Format("2006-01")
	currDueDate := time.Date(now.Year(), now.Month(), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	prevDueDate := time.Date(prevMonth.Year(), prevMonth.Month(), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	overdueDueDate := now.AddDate(0, 0, -6).Format("2006-01-02")

	ownerID := "11111111-1111-4111-8111-111111111101"
	tenantDemoID := "22222222-2222-4222-8222-222222222201" // Ananya Deshmukh (Explore as Tenant)
	contractor1ID := "cccccccc-cccc-4ccc-8ccc-ccccccccccc1"
	contractor2ID := "cccccccc-cccc-4ccc-8ccc-ccccccccccc2"

	users := []demoUser{
		{ID: ownerID, FullName: "Aravind Krishnan (Propcare NW)", Email: "owner@rentsync.demo", Phone: "+91 98450 11220", Password: "DemoOwner2026!", Role: domain.RoleOwner},
		{ID: contractor1ID, FullName: "Kiran Deshpande", Email: "contractor@rentsync.demo", Phone: "+91 98451 77880", Password: "DemoContractor2026!", Role: domain.RoleContractor},
		{ID: contractor2ID, FullName: "Suresh Babu", Email: "contractor2@rentsync.demo", Phone: "+91 98451 77881", Password: "DemoContractor2026!", Role: domain.RoleContractor},
		{ID: tenantDemoID, FullName: "Ananya Deshmukh", Email: "tenant@rentsync.demo", Phone: "+91 98201 44510", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222202", FullName: "Rohan Kulkarni", Email: "rohan.kulkarni@rentsync.demo", Phone: "+91 98201 44511", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222203", FullName: "Priya Nair", Email: "priya.nair@rentsync.demo", Phone: "+91 98201 44512", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222204", FullName: "Vikramaditya Joshi", Email: "vikram.joshi@rentsync.demo", Phone: "+91 98201 44513", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222205", FullName: "Meera Subramanian", Email: "meera.s@rentsync.demo", Phone: "+91 98201 44514", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222206", FullName: "Arjun Malhotra", Email: "arjun.m@rentsync.demo", Phone: "+91 98201 44515", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222207", FullName: "Kavya Reddy", Email: "kavya.reddy@rentsync.demo", Phone: "+91 98201 44516", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222208", FullName: "Siddharth Verma", Email: "siddharth.v@rentsync.demo", Phone: "+91 98201 44517", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222209", FullName: "Neha Chatterjee", Email: "neha.c@rentsync.demo", Phone: "+91 98201 44518", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222210", FullName: "Kabir Mehta", Email: "kabir.mehta@rentsync.demo", Phone: "+91 98201 44519", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222211", FullName: "Divya Iyer", Email: "divya.iyer@rentsync.demo", Phone: "+91 98201 44520", Password: "DemoTenant2026!", Role: domain.RoleTenant},
	}
	for _, u := range users {
		if err := upsertDemoUser(ctx, db, u, now); err != nil {
			return fmt.Errorf("seed user %s: %w", u.Email, err)
		}
	}

	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO vendor_profiles
		(user_id, company_name, specialty, service_area, hourly_rate_cents, created_at, updated_at)
		VALUES
		(?, 'Apex Plumbing & MEP', 'PLUMBING', 'Indiranagar & Koramangala, Bengaluru', 85000, ?, ?),
		(?, 'VoltCraft Electricals', 'ELECTRICAL', 'Central Bengaluru & Pune', 95000, ?, ?)`,
		contractor1ID, now, now, contractor2ID, now, now); err != nil {
		return err
	}

	propA := "33333333-3333-4333-8333-333333333301" // Willow Creek Residences (12 units: 9 occupied, 3 vacant)
	propB := "33333333-3333-4333-8333-333333333302" // Oakwood Family Homes (4 units: 2 occupied, 2 vacant)

	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO properties
		(id, owner_user_id, name, address, property_type, floors, description, created_at, updated_at)
		VALUES
		(?, ?, 'Willow Creek Residences', '14th Main Rd, Indiranagar, Bengaluru 560038', 'APARTMENT', 3, '3-floor residential apartment building with 12 units managed by Propcare NW.', ?, ?),
		(?, ?, 'Oakwood Family Homes', 'Lane 6, Koregaon Park, Pune 411001', 'TOWNHOUSE', 2, '2-floor boutique family townhomes with private courtyards.', ?, ?)`,
		propA, ownerID, now, now, propB, ownerID, now, now); err != nil {
		return err
	}

	unitSeeds := []struct {
		id, propID, num, status string
		floor, beds             int
		baths                   float64
		rentCents               int64
	}{
		// Willow Creek Residences — Floor 1 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444101", propA, "101", "OCCUPIED", 1, 2, 2.0, 2800000},
		{"44444444-4444-4444-8444-444444444102", propA, "102", "OCCUPIED", 1, 2, 2.0, 2850000},
		{"44444444-4444-4444-8444-444444444103", propA, "103", "OCCUPIED", 1, 1, 1.0, 2400000},
		{"44444444-4444-4444-8444-444444444104", propA, "104", "VACANT", 1, 2, 2.0, 2800000},
		// Willow Creek Residences — Floor 2 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444201", propA, "201", "OCCUPIED", 2, 2, 2.0, 3200000},
		{"44444444-4444-4444-8444-444444444202", propA, "202", "OCCUPIED", 2, 2, 2.0, 3100000},
		{"44444444-4444-4444-8444-444444444203", propA, "203", "OCCUPIED", 2, 3, 2.5, 3600000},
		{"44444444-4444-4444-8444-444444444204", propA, "204", "VACANT", 2, 2, 2.0, 3100000},
		// Willow Creek Residences — Floor 3 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444301", propA, "301", "OCCUPIED", 3, 3, 2.5, 3800000},
		{"44444444-4444-4444-8444-444444444302", propA, "302", "OCCUPIED", 3, 2, 2.0, 3300000},
		{"44444444-4444-4444-8444-444444444303", propA, "303", "OCCUPIED", 3, 3, 3.0, 4000000},
		{"44444444-4444-4444-8444-444444444304", propA, "304", "VACANT", 3, 2, 2.0, 3300000},
		// Oakwood Family Homes — 4 units (2 occupied, 2 vacant)
		{"44444444-4444-4444-8444-444444444401", propB, "A1", "OCCUPIED", 1, 3, 2.5, 4500000},
		{"44444444-4444-4444-8444-444444444402", propB, "A2", "VACANT", 1, 3, 2.5, 4500000},
		{"44444444-4444-4444-8444-444444444403", propB, "B1", "OCCUPIED", 2, 3, 3.0, 4800000},
		{"44444444-4444-4444-8444-444444444404", propB, "B2", "VACANT", 2, 3, 3.0, 4800000},
	}
	for _, u := range unitSeeds {
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO units
			(id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.id, u.propID, u.num, u.floor, u.beds, u.baths, u.rentCents, u.status, now, now); err != nil {
			return err
		}
	}

	leaseSeeds := []struct {
		leaseID, propID, unitID, tenantID string
		rentCents                         int64
		startDate, endDate                string
	}{
		{"55555555-5555-4555-8555-555555555501", propA, "44444444-4444-4444-8444-444444444201", tenantDemoID, 3200000, "2026-04-01", "2027-03-31"},
		{"55555555-5555-4555-8555-555555555502", propA, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", 2800000, "2026-02-01", "2027-01-31"},
		{"55555555-5555-4555-8555-555555555503", propA, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", 2850000, "2026-05-01", "2027-04-30"},
		{"55555555-5555-4555-8555-555555555504", propA, "44444444-4444-4444-8444-444444444103", "22222222-2222-4222-8222-222222222204", 2400000, "2026-06-01", "2027-05-31"},
		{"55555555-5555-4555-8555-555555555505", propA, "44444444-4444-4444-8444-444444444202", "22222222-2222-4222-8222-222222222205", 3100000, "2026-03-01", "2027-02-28"},
		{"55555555-5555-4555-8555-555555555506", propA, "44444444-4444-4444-8444-444444444203", "22222222-2222-4222-8222-222222222206", 3600000, "2026-07-01", "2027-06-30"},
		{"55555555-5555-4555-8555-555555555507", propA, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", 3800000, "2026-01-15", "2027-01-14"},
		{"55555555-5555-4555-8555-555555555508", propA, "44444444-4444-4444-8444-444444444302", "22222222-2222-4222-8222-222222222208", 3300000, "2026-08-01", "2027-07-31"},
		{"55555555-5555-4555-8555-555555555509", propA, "44444444-4444-4444-8444-444444444303", "22222222-2222-4222-8222-222222222209", 4000000, "2026-09-01", "2027-08-31"},
		{"55555555-5555-4555-8555-555555555510", propB, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", 4500000, "2026-04-01", "2027-03-31"},
		{"55555555-5555-4555-8555-555555555511", propB, "44444444-4444-4444-8444-444444444403", "22222222-2222-4222-8222-222222222211", 4800000, "2026-05-15", "2027-05-14"},
	}
	for _, l := range leaseSeeds {
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO property_tenants (property_id, tenant_user_id, joined_at) VALUES (?, ?, ?)`,
			l.propID, l.tenantID, now); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO leases
			(id, property_id, unit_id, tenant_user_id, monthly_rent_cents, lease_start, lease_end, move_in_status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?)`,
			l.leaseID, l.propID, l.unitID, l.tenantID, l.rentCents, l.startDate, l.endDate, now, now); err != nil {
			return err
		}
	}

	// Rent payments: mix of PAID, DUE, OVERDUE, PARTIALLY_PAID (reconciled in INR)
	paymentSeeds := []struct {
		id, leaseID, propID, unitID, tenantID, period, dueDate, status, method, ref string
		expected, paid                                                              int64
		paidAt                                                                      any
	}{
		{"66666666-6666-4666-8666-666666666601", "55555555-5555-4555-8555-555555555501", propA, "44444444-4444-4444-8444-444444444201", tenantDemoID, prevPeriod, prevDueDate, "PAID", "UPI", "UPI-WC201-PREV", 3200000, 3200000, now},
		{"66666666-6666-4666-8666-666666666602", "55555555-5555-4555-8555-555555555501", propA, "44444444-4444-4444-8444-444444444201", tenantDemoID, currPeriod, currDueDate, "DUE", "", "", 3200000, 0, nil},
		{"66666666-6666-4666-8666-666666666603", "55555555-5555-4555-8555-555555555502", propA, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", currPeriod, currDueDate, "PAID", "NEFT", "NEFT-WC101-CURR", 2800000, 2800000, now},
		{"66666666-6666-4666-8666-666666666604", "55555555-5555-4555-8555-555555555503", propA, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", currPeriod, overdueDueDate, "OVERDUE", "", "", 2850000, 0, nil},
		{"66666666-6666-4666-8666-666666666605", "55555555-5555-4555-8555-555555555507", propA, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", currPeriod, currDueDate, "PARTIALLY_PAID", "UPI", "UPI-WC301-PART", 3800000, 2000000, now},
		{"66666666-6666-4666-8666-666666666606", "55555555-5555-4555-8555-555555555510", propB, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", currPeriod, currDueDate, "PAID", "BANK_TRANSFER", "IMPS-OW-A1", 4500000, 4500000, now},
	}
	for _, p := range paymentSeeds {
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO rent_payments
			(id, lease_id, property_id, unit_id, tenant_user_id, billing_period, due_date, expected_cents, paid_cents, status, payment_method, reference_code, paid_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.id, p.leaseID, p.propID, p.unitID, p.tenantID, p.period, p.dueDate, p.expected, p.paid, p.status, p.method, p.ref, p.paidAt, now, now); err != nil {
			return err
		}
	}

	// 5 varied maintenance requests
	maintSeeds := []struct {
		id, propID, unitID, reporterID, assigned, room, cat, prio, status, title, desc string
	}{
		{"77777777-7777-4777-8777-777777777701", propA, "44444444-4444-4444-8444-444444444201", tenantDemoID, "", "Bathroom", "PLUMBING", "HIGH", "OPEN", "Bathroom water leakage", "Steady dripping from the hot-water angle valve behind the master bathroom vanity; dampness spreading near the skirting tile."},
		{"77777777-7777-4777-8777-777777777702", propA, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", "Ramesh Electricals & Appliances", "Kitchen", "APPLIANCE", "MEDIUM", "IN_PROGRESS", "Kitchen exhaust malfunction", "Chimney exhaust motor hums but suction fan blades are not spinning during cooking."},
		{"77777777-7777-4777-8777-777777777703", propA, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", "", "Bedroom", "ELECTRICAL", "HIGH", "OPEN", "Bedroom electrical issue", "16A AC wall socket in the primary bedroom tripped the MCB twice this morning."},
		{"77777777-7777-4777-8777-777777777704", propA, "44444444-4444-4444-8444-444444444201", tenantDemoID, "Propcare Painting Crew", "Living Room", "STRUCTURAL", "LOW", "RESOLVED", "Living room paint damage", "Minor blistered paint patch near balcony sliding door; scraped, primed, and repainted."},
		{"77777777-7777-4777-8777-777777777705", propA, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", "Propcare NW Facility Team", "Exterior / Common", "ELECTRICAL", "MEDIUM", "IN_PROGRESS", "Common-area lighting issue", "Ground-floor corridor motion sensor LED outside Unit 101 flickers intermittently after 7 PM."},
	}
	for _, m := range maintSeeds {
		var resolvedAt any
		if m.status == "RESOLVED" {
			resolvedAt = now.Add(-24 * time.Hour)
		}
		if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO maintenance_requests
			(id, property_id, unit_id, reporter_user_id, assigned_to, room_location, category, priority, status, title, description, created_at, updated_at, resolved_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.id, m.propID, m.unitID, m.reporterID, m.assigned, m.room, m.cat, m.prio, m.status, m.title, m.desc, now, now, resolvedAt); err != nil {
			return err
		}
	}

	// Audit logs for maintenance requests
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES
		('77777777-7777-4777-8777-777777778001', '77777777-7777-4777-8777-777777777701', ?, '', 'OPEN', 'Tenant submitted bathroom leakage report', FALSE, ?),
		('77777777-7777-4777-8777-777777778002', '77777777-7777-4777-8777-777777777702', ?, 'OPEN', 'IN_PROGRESS', 'Assigned technician to inspect chimney capacitor', FALSE, ?),
		('77777777-7777-4777-8777-777777778003', '77777777-7777-4777-8777-777777777704', ?, 'IN_PROGRESS', 'RESOLVED', 'Wall repainted and inspected; tenant confirmed completion', FALSE, ?)`,
		tenantDemoID, now.Add(-6*time.Hour), ownerID, now.Add(-4*time.Hour), ownerID, now.Add(-24*time.Hour)); err != nil {
		return err
	}

	// Inspections (GOOD, FAIR, NEEDS_REPAIR) connected to 3D twin
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO inspections
		(id, property_id, unit_id, inspector_user_id, overall_rating, health_score, notes, inspected_at, created_at)
		VALUES
		('88888888-8888-4888-8888-888888888801', ?, '44444444-4444-4444-8444-444444444201', ?, 'FAIR', 63, 'Bathroom valve defect flagged for urgent plumbing follow-up.', ?, ?),
		('88888888-8888-4888-8888-888888888802', ?, '44444444-4444-4444-8444-444444444101', ?, 'GOOD', 100, 'Unit in excellent condition.', ?, ?),
		('88888888-8888-4888-8888-888888888803', ?, '44444444-4444-4444-8444-444444444301', ?, 'NEEDS_REPAIR', 45, 'Primary bedroom MCB tripping requires electrician inspection.', ?, ?)`,
		propA, ownerID, now.Add(-12*time.Hour), now,
		propA, ownerID, now.Add(-48*time.Hour), now,
		propA, ownerID, now.Add(-2*time.Hour), now); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO inspection_items
		(id, inspection_id, room_area, rating, notes, defect_detected)
		VALUES
		('88888888-8888-4888-8888-888888888901', '88888888-8888-4888-8888-888888888801', 'Bathroom', 'NEEDS_REPAIR', 'Angle valve seepage behind vanity', TRUE),
		('88888888-8888-4888-8888-888888888902', '88888888-8888-4888-8888-888888888801', 'Living Room', 'GOOD', 'Freshly repainted', FALSE),
		('88888888-8888-4888-8888-888888888903', '88888888-8888-4888-8888-888888888802', 'Kitchen', 'GOOD', 'All fittings dry and secure', FALSE),
		('88888888-8888-4888-8888-888888888904', '88888888-8888-4888-8888-888888888803', 'Bedroom', 'NEEDS_REPAIR', '16A AC socket tripping MCB', TRUE),
		('88888888-8888-4888-8888-888888888905', '88888888-8888-4888-8888-888888888803', 'Bathroom', 'FAIR', 'Minor grout wear', FALSE)`); err != nil {
		return err
	}

	// Notifications
	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO notifications
		(id, user_id, kind, title, body, is_read, created_at)
		VALUES
		('99999999-9999-4999-8999-999999999901', ?, 'MAINTENANCE', 'High-priority plumbing issue in Unit 201', 'Ananya Deshmukh reported: Bathroom water leakage', FALSE, ?),
		('99999999-9999-4999-8999-999999999902', ?, 'INSPECTION', 'Unit 301 flagged NEEDS_REPAIR', 'Bedroom electrical issue requires electrician dispatch.', FALSE, ?),
		('99999999-9999-4999-8999-999999999903', ?, 'PAYMENT', 'Monthly rent statement due', 'Willow Creek Residences Unit 201 rent (₹32,000) is due.', FALSE, ?),
		('99999999-9999-4999-8999-999999999904', ?, 'MAINTENANCE', 'Living room paint damage resolved', 'Your maintenance request was marked RESOLVED.', TRUE, ?)`,
		ownerID, now, ownerID, now, tenantDemoID, now, tenantDemoID, now.Add(-24*time.Hour)); err != nil {
		return err
	}

	// Assign contractors & seed competing repair quotations for comparison
	if _, err := db.ExecContext(ctx, `UPDATE maintenance_requests SET assigned_vendor_id = ?, verified_at = ?, verified_by_user_id = ? WHERE id = '77777777-7777-4777-8777-777777777704' AND assigned_vendor_id IS NULL`,
		contractor1ID, now.Add(-12*time.Hour), ownerID); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `UPDATE maintenance_requests SET assigned_vendor_id = ? WHERE id = '77777777-7777-4777-8777-777777777705' AND assigned_vendor_id IS NULL`,
		contractor2ID); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, `INSERT IGNORE INTO maintenance_quotations
		(id, request_id, vendor_user_id, amount_cents, estimated_days, scope_notes, status, reviewed_by_user_id, review_note, reviewed_at, created_at)
		VALUES
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1', '77777777-7777-4777-8777-777777777701', ?, 240000, 1, 'Replace brass hot-water angle valve, PTFE seal, and pressure-test vanity line.', 'PENDING', NULL, '', NULL, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2', '77777777-7777-4777-8777-777777777701', ?, 310000, 2, 'Full under-sink valve & braided hose replacement with waterproof silicone resealing.', 'PENDING', NULL, '', NULL, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa3', '77777777-7777-4777-8777-777777777704', ?, 450000, 2, 'Scrape damp patch, apply damp-proof primer, and 2 coats emulsion paint.', 'APPROVED', ?, 'Approved for immediate execution', ?, ?)`,
		contractor1ID, now.Add(-3*time.Hour),
		contractor2ID, now.Add(-2*time.Hour),
		contractor1ID, ownerID, now.Add(-30*time.Hour), now.Add(-32*time.Hour)); err != nil {
		return err
	}

	log.Println("Realistic Propcare NW demo portfolio seeded successfully.")
	return nil
}

func resetDemoData(ctx context.Context, db *sql.DB) error {
	// Strictly delete only deterministic demo IDs so real user records are never touched.
	queries := []string{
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
		if _, err := db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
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
