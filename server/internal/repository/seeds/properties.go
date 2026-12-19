package seeds

import (
	"context"
	"database/sql"
	"time"
)

func seedPropertiesAndUnits(ctx context.Context, tx *sql.Tx, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO properties
		(id, owner_user_id, name, address, property_type, floors, description, created_at, updated_at)
		VALUES
		(?, ?, 'Willow Creek Residences', '14th Main Rd, Indiranagar, Bengaluru 560038', 'APARTMENT', 3, '3-floor residential apartment building with 12 units (1BHK, 2BHK, 3BHK) managed by Propcare NW. Includes covered parking, rainwater harvesting, and 24x7 DG backup.', ?, ?),
		(?, ?, 'Oakwood Family Homes', 'Lane 6, Koregaon Park, Pune 411001', 'TOWNHOUSE', 2, '2-floor boutique family townhomes with private courtyards, solar water heating, and gated security.', ?, ?),
		(?, ?, 'Cedar Grove Apartments', '80 Feet Rd, Koramangala 4th Block, Bengaluru 560034', 'APARTMENT', 2, '2-floor modern apartment block owned by Cedar Estates featuring 4 spacious 2BHK and 3BHK residences.', ?, ?)`,
		PropWillowID, Owner1ID, now, now,
		PropOakwoodID, Owner1ID, now, now,
		PropCedarID, Owner2ID, now, now,
	); err != nil {
		return err
	}

	unitSeeds := []struct {
		id, propID, num, status string
		floor, beds             int
		baths                   float64
		rentCents               int64
	}{
		// Willow Creek Residences — Floor 1 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444101", PropWillowID, "101", "OCCUPIED", 1, 2, 2.0, 2800000},
		{"44444444-4444-4444-8444-444444444102", PropWillowID, "102", "OCCUPIED", 1, 2, 2.0, 2850000},
		{"44444444-4444-4444-8444-444444444103", PropWillowID, "103", "OCCUPIED", 1, 1, 1.0, 2400000},
		{"44444444-4444-4444-8444-444444444104", PropWillowID, "104", "VACANT", 1, 2, 2.0, 2800000},
		// Willow Creek Residences — Floor 2 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444201", PropWillowID, "201", "OCCUPIED", 2, 2, 2.0, 3200000},
		{"44444444-4444-4444-8444-444444444202", PropWillowID, "202", "OCCUPIED", 2, 2, 2.0, 3100000},
		{"44444444-4444-4444-8444-444444444203", PropWillowID, "203", "OCCUPIED", 2, 3, 2.5, 3600000},
		{"44444444-4444-4444-8444-444444444204", PropWillowID, "204", "VACANT", 2, 2, 2.0, 3100000},
		// Willow Creek Residences — Floor 3 (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444301", PropWillowID, "301", "OCCUPIED", 3, 3, 2.5, 3800000},
		{"44444444-4444-4444-8444-444444444302", PropWillowID, "302", "OCCUPIED", 3, 2, 2.0, 3300000},
		{"44444444-4444-4444-8444-444444444303", PropWillowID, "303", "OCCUPIED", 3, 3, 3.0, 4000000},
		{"44444444-4444-4444-8444-444444444304", PropWillowID, "304", "VACANT", 3, 2, 2.0, 3300000},
		// Oakwood Family Homes — 4 units (2 occupied, 2 vacant)
		{"44444444-4444-4444-8444-444444444401", PropOakwoodID, "A1", "OCCUPIED", 1, 3, 2.5, 4500000},
		{"44444444-4444-4444-8444-444444444402", PropOakwoodID, "A2", "VACANT", 1, 3, 2.5, 4500000},
		{"44444444-4444-4444-8444-444444444403", PropOakwoodID, "B1", "OCCUPIED", 2, 3, 3.0, 4800000},
		{"44444444-4444-4444-8444-444444444404", PropOakwoodID, "B2", "VACANT", 2, 3, 3.0, 4800000},
		// Cedar Grove Apartments — 4 units (3 occupied, 1 vacant)
		{"44444444-4444-4444-8444-444444444501", PropCedarID, "G1", "OCCUPIED", 1, 2, 2.0, 3000000},
		{"44444444-4444-4444-8444-444444444502", PropCedarID, "G2", "OCCUPIED", 1, 1, 1.0, 2200000},
		{"44444444-4444-4444-8444-444444444503", PropCedarID, "F1", "OCCUPIED", 2, 3, 2.5, 3900000},
		{"44444444-4444-4444-8444-444444444504", PropCedarID, "F2", "VACANT", 2, 2, 2.0, 3100000},
	}

	for _, u := range unitSeeds {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO units
			(id, property_id, unit_number, floor_number, bedrooms, bathrooms, monthly_rent_cents, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.id, u.propID, u.num, u.floor, u.beds, u.baths, u.rentCents, u.status, now, now); err != nil {
			return err
		}
	}
	return nil
}

func seedTenantsAndLeases(ctx context.Context, tx *sql.Tx, now time.Time) error {
	leaseSeeds := []struct {
		leaseID, propID, unitID, tenantID string
		rentCents                         int64
		startDate, endDate                string
	}{
		{"55555555-5555-4555-8555-555555555501", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, 3200000, "2026-04-01", "2027-03-31"},
		{"55555555-5555-4555-8555-555555555502", PropWillowID, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", 2800000, "2026-02-01", "2027-01-31"},
		{"55555555-5555-4555-8555-555555555503", PropWillowID, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", 2850000, "2026-05-01", "2027-04-30"},
		{"55555555-5555-4555-8555-555555555504", PropWillowID, "44444444-4444-4444-8444-444444444103", "22222222-2222-4222-8222-222222222204", 2400000, "2026-06-01", "2027-05-31"},
		{"55555555-5555-4555-8555-555555555505", PropWillowID, "44444444-4444-4444-8444-444444444202", "22222222-2222-4222-8222-222222222205", 3100000, "2026-03-01", "2027-02-28"},
		{"55555555-5555-4555-8555-555555555506", PropWillowID, "44444444-4444-4444-8444-444444444203", "22222222-2222-4222-8222-222222222206", 3600000, "2026-07-01", "2027-06-30"},
		{"55555555-5555-4555-8555-555555555507", PropWillowID, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", 3800000, "2026-01-15", "2027-01-14"},
		{"55555555-5555-4555-8555-555555555508", PropWillowID, "44444444-4444-4444-8444-444444444302", "22222222-2222-4222-8222-222222222208", 3300000, "2026-08-01", "2027-07-31"},
		{"55555555-5555-4555-8555-555555555509", PropWillowID, "44444444-4444-4444-8444-444444444303", "22222222-2222-4222-8222-222222222209", 4000000, "2026-09-01", "2027-08-31"},
		{"55555555-5555-4555-8555-555555555510", PropOakwoodID, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", 4500000, "2026-04-01", "2027-03-31"},
		{"55555555-5555-4555-8555-555555555511", PropOakwoodID, "44444444-4444-4444-8444-444444444403", "22222222-2222-4222-8222-222222222211", 4800000, "2026-05-15", "2027-05-14"},
		{"55555555-5555-4555-8555-555555555512", PropCedarID, "44444444-4444-4444-8444-444444444501", "22222222-2222-4222-8222-222222222212", 3000000, "2026-03-15", "2027-03-14"},
		{"55555555-5555-4555-8555-555555555513", PropCedarID, "44444444-4444-4444-8444-444444444502", "22222222-2222-4222-8222-222222222213", 2200000, "2026-06-01", "2027-05-31"},
		{"55555555-5555-4555-8555-555555555514", PropCedarID, "44444444-4444-4444-8444-444444444503", "22222222-2222-4222-8222-222222222214", 3900000, "2026-07-01", "2027-06-30"},
	}

	for _, l := range leaseSeeds {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO property_tenants (property_id, tenant_user_id, joined_at) VALUES (?, ?, ?)`,
			l.propID, l.tenantID, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO leases
			(id, property_id, unit_id, tenant_user_id, monthly_rent_cents, lease_start, lease_end, move_in_status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?)`,
			l.leaseID, l.propID, l.unitID, l.tenantID, l.rentCents, l.startDate, l.endDate, now, now); err != nil {
			return err
		}
	}
	return nil
}
