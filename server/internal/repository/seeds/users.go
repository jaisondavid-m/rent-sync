package seeds

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"server/internal/domain"
)

type demoUser struct {
	ID       string
	FullName string
	Email    string
	Phone    string
	Password string
	Role     string
}

func seedUsers(ctx context.Context, tx *sql.Tx, now time.Time) error {
	users := []demoUser{
		// 2 Property Owners
		{ID: Owner1ID, FullName: "Aravind Krishnan (Propcare NW)", Email: "owner@rentsync.demo", Phone: "+91 98450 11220", Password: "DemoOwner2026!", Role: domain.RoleOwner},
		{ID: Owner2ID, FullName: "Meera Kapoor (Cedar Estates)", Email: "meera.kapoor@example.com", Phone: "+91 98450 22334", Password: "DemoOwner2026!", Role: domain.RoleOwner},

		// 4 Contractors / Vendors
		{ID: Contractor1ID, FullName: "Kiran Deshpande", Email: "contractor@rentsync.demo", Phone: "+91 98451 77880", Password: "DemoContractor2026!", Role: domain.RoleContractor},
		{ID: Contractor2ID, FullName: "Suresh Babu", Email: "contractor2@rentsync.demo", Phone: "+91 98451 77881", Password: "DemoContractor2026!", Role: domain.RoleContractor},
		{ID: Contractor3ID, FullName: "Deepak Sharma", Email: "deepak.sharma@example.com", Phone: "+91 98451 77882", Password: "DemoContractor2026!", Role: domain.RoleContractor},
		{ID: Contractor4ID, FullName: "Ravi Menon", Email: "ravi.menon@example.com", Phone: "+91 98451 77883", Password: "DemoContractor2026!", Role: domain.RoleContractor},

		// 14 Tenants (assigned across Willow Creek, Oakwood, and Cedar Grove)
		{ID: TenantDemoID, FullName: "Ananya Deshmukh", Email: "tenant@rentsync.demo", Phone: "+91 98201 44510", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222202", FullName: "Rohan Kulkarni", Email: "rohan.kulkarni@example.com", Phone: "+91 98201 44511", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222203", FullName: "Priya Nair", Email: "priya.nair@example.com", Phone: "+91 98201 44512", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222204", FullName: "Vikramaditya Joshi", Email: "vikram.joshi@example.com", Phone: "+91 98201 44513", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222205", FullName: "Meera Subramanian", Email: "meera.s@example.com", Phone: "+91 98201 44514", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222206", FullName: "Arjun Malhotra", Email: "arjun.m@example.com", Phone: "+91 98201 44515", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222207", FullName: "Kavya Reddy", Email: "kavya.reddy@example.com", Phone: "+91 98201 44516", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222208", FullName: "Siddharth Verma", Email: "siddharth.v@example.com", Phone: "+91 98201 44517", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222209", FullName: "Neha Chatterjee", Email: "neha.c@example.com", Phone: "+91 98201 44518", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222210", FullName: "Kabir Mehta", Email: "kabir.mehta@example.com", Phone: "+91 98201 44519", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222211", FullName: "Divya Iyer", Email: "divya.iyer@example.com", Phone: "+91 98201 44520", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222212", FullName: "Aarav Sengupta", Email: "aarav.sengupta@example.com", Phone: "+91 98201 44521", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222213", FullName: "Ishita Banerjee", Email: "ishita.banerjee@example.com", Phone: "+91 98201 44522", Password: "DemoTenant2026!", Role: domain.RoleTenant},
		{ID: "22222222-2222-4222-8222-222222222214", FullName: "Nikhil Rao", Email: "nikhil.rao@example.com", Phone: "+91 98201 44523", Password: "DemoTenant2026!", Role: domain.RoleTenant},
	}
	for _, u := range users {
		if err := upsertDemoUser(ctx, tx, u, now); err != nil {
			return err
		}
	}

	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO vendor_profiles
		(user_id, company_name, specialty, service_area, hourly_rate_cents, created_at, updated_at)
		VALUES
		(?, 'Apex Plumbing & MEP', 'PLUMBING', 'Indiranagar & Koramangala, Bengaluru', 85000, ?, ?),
		(?, 'VoltCraft Electricals', 'ELECTRICAL', 'Central Bengaluru & Pune', 95000, ?, ?),
		(?, 'BreezeLine HVAC Services', 'HVAC', 'Bengaluru East & South', 110000, ?, ?),
		(?, 'Crestline Civil & Carpentry', 'STRUCTURAL', 'Indiranagar, HSR & Koregaon Park', 90000, ?, ?)`,
		Contractor1ID, now, now,
		Contractor2ID, now, now,
		Contractor3ID, now, now,
		Contractor4ID, now, now,
	)
	return err
}

func upsertDemoUser(ctx context.Context, tx *sql.Tx, u demoUser, now time.Time) error {
	var existingID string
	err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? OR email = ? LIMIT 1`, u.ID, u.Email).Scan(&existingID)
	if err == nil {
		if existingID == u.ID {
			_, err = tx.ExecContext(ctx, `UPDATE users SET full_name = ?, email = ?, phone = ? WHERE id = ?`,
				u.FullName, u.Email, u.Phone, u.ID)
			return err
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO users
		(id, full_name, email, phone, password_hash, user_role, status, email_verified_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.FullName, u.Email, u.Phone, string(hash), u.Role, domain.StatusActive, now, now)
	return err
}
