package seeds

import (
	"context"
	"database/sql"
	"time"
)

func seedMaintenanceAndVendors(ctx context.Context, tx *sql.Tx, now time.Time) error {
	// 16 realistic maintenance requests across Willow Creek, Oakwood, and Cedar Grove
	// Room locations match buildingGeometry.js ROOM_OFFSETS:
	// Kitchen, Bathroom, Living Room, Bedroom, HVAC / Utility, Exterior / Common
	maintSeeds := []struct {
		id, propID, unitID, reporterID, assignedName, vendorID, room, cat, prio, status, title, desc string
		resolvedOffset, verifiedOffset                                                               int
		verifiedBy                                                                                   string
	}{
		{"77777777-7777-4777-8777-777777777701", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, "", "", "Bathroom", "PLUMBING", "HIGH", "OPEN", "Bathroom water leakage", "Steady dripping from the hot-water angle valve behind the master bathroom vanity; dampness spreading near the skirting tile.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777702", PropWillowID, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", "VoltCraft Electricals", Contractor2ID, "Kitchen", "APPLIANCE", "MEDIUM", "IN_PROGRESS", "Kitchen exhaust malfunction", "Chimney exhaust motor hums but suction fan blades are not spinning during cooking.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777703", PropWillowID, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", "", "", "Bedroom", "ELECTRICAL", "HIGH", "OPEN", "Bedroom electrical issue", "16A AC wall socket in the primary bedroom tripped the MCB twice this morning.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777704", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, "Apex Plumbing & MEP", Contractor1ID, "Living Room", "STRUCTURAL", "LOW", "RESOLVED", "Living room paint damage", "Minor blistered paint patch near balcony sliding door; scraped, primed, and repainted.", 24, 12, Owner1ID},
		{"77777777-7777-4777-8777-777777777705", PropWillowID, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", "VoltCraft Electricals", Contractor2ID, "Exterior / Common", "ELECTRICAL", "MEDIUM", "IN_PROGRESS", "Common-area lighting issue", "Ground-floor corridor motion sensor LED outside Unit 101 flickers intermittently after 7 PM.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777706", PropWillowID, "44444444-4444-4444-8444-444444444202", "22222222-2222-4222-8222-222222222205", "BreezeLine HVAC Services", Contractor3ID, "HVAC / Utility", "HVAC", "HIGH", "IN_PROGRESS", "Split AC low cooling & drain block", "Living room 1.5T split AC indoor unit is dripping condensate onto the utility ledge.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777707", PropWillowID, "44444444-4444-4444-8444-444444444203", "22222222-2222-4222-8222-222222222206", "Apex Plumbing & MEP", Contractor1ID, "Bathroom", "APPLIANCE", "MEDIUM", "RESOLVED", "Storage water heater thermostat trip", "25L geyser resets its thermal cutout after 8 minutes of heating.", 36, 0, ""},
		{"77777777-7777-4777-8777-777777777708", PropWillowID, "44444444-4444-4444-8444-444444444302", "22222222-2222-4222-8222-222222222208", "", "", "Living Room", "GENERAL", "MEDIUM", "OPEN", "Main door mortise lock jamming", "Deadbolt requires heavy force to engage when locking from outside.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777709", PropWillowID, "44444444-4444-4444-8444-444444444303", "22222222-2222-4222-8222-222222222209", "Crestline Civil & Carpentry", Contractor4ID, "Bedroom", "STRUCTURAL", "HIGH", "OPEN", "Hairline plaster crack above lintel", "Diagonal hairline crack (~45 cm) observed above the guest bedroom window lintel.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777710", PropWillowID, "44444444-4444-4444-8444-444444444103", "22222222-2222-4222-8222-222222222204", "", "", "Kitchen", "PLUMBING", "LOW", "CANCELLED", "Kitchen sink aerator splash", "Tenant cleaned aerator mesh personally; issue resolved without dispatch.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777711", PropOakwoodID, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", "Crestline Civil & Carpentry", Contractor4ID, "Exterior / Common", "STRUCTURAL", "MEDIUM", "RESOLVED", "Courtyard gate hinge alignment", "Wrought-iron side gate dragging on paver block; hinge re-welded and painted.", 48, 24, Owner1ID},
		{"77777777-7777-4777-8777-777777777712", PropOakwoodID, "44444444-4444-4444-8444-444444444403", "22222222-2222-4222-8222-222222222211", "BreezeLine HVAC Services", Contractor3ID, "HVAC / Utility", "HVAC", "LOW", "OPEN", "Annual HVAC preventive servicing", "Pre-summer filter cleaning and refrigerant pressure check for 2 bedrooms.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777713", PropCedarID, "44444444-4444-4444-8444-444444444501", "22222222-2222-4222-8222-222222222212", "Apex Plumbing & MEP", Contractor1ID, "Kitchen", "PLUMBING", "URGENT", "OPEN", "Kitchen P-trap joint leak", "Water pooling inside under-sink cabinet whenever dishwasher drains.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777714", PropCedarID, "44444444-4444-4444-8444-444444444502", "22222222-2222-4222-8222-222222222213", "VoltCraft Electricals", Contractor2ID, "Bathroom", "ELECTRICAL", "MEDIUM", "IN_PROGRESS", "Bathroom exhaust & mirror light fault", "Exhaust fan switch sparks faintly when toggled.", 0, 0, ""},
		{"77777777-7777-4777-8777-777777777715", PropCedarID, "44444444-4444-4444-8444-444444444503", "22222222-2222-4222-8222-222222222214", "Crestline Civil & Carpentry", Contractor4ID, "Living Room", "GENERAL", "LOW", "RESOLVED", "Balcony sliding track roller replacement", "Replaced worn nylon rollers on balcony UPVC slider.", 72, 48, Owner2ID},
		{"77777777-7777-4777-8777-777777777716", PropOakwoodID, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", "", "", "Bathroom", "PLUMBING", "MEDIUM", "OPEN", "Overhead shower diverter stiff", "Mixer diverter knob sticks between spout and rain-shower mode.", 0, 0, ""},
	}

	for _, m := range maintSeeds {
		var assignedVendor any
		if m.vendorID != "" {
			assignedVendor = m.vendorID
		}
		var resolvedAt any
		if m.resolvedOffset > 0 {
			resolvedAt = now.Add(-time.Duration(m.resolvedOffset) * time.Hour)
		}
		var verifiedAt, verifiedBy any
		if m.verifiedOffset > 0 && m.verifiedBy != "" {
			verifiedAt = now.Add(-time.Duration(m.verifiedOffset) * time.Hour)
			verifiedBy = m.verifiedBy
		}
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO maintenance_requests
			(id, property_id, unit_id, reporter_user_id, assigned_to, assigned_vendor_id, room_location, category, priority, status, title, description, created_at, updated_at, resolved_at, verified_at, verified_by_user_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.id, m.propID, m.unitID, m.reporterID, m.assignedName, assignedVendor, m.room, m.cat, m.prio, m.status, m.title, m.desc, now.Add(-72*time.Hour), now, resolvedAt, verifiedAt, verifiedBy); err != nil {
			return err
		}
	}

	// Competing quotations (PENDING, APPROVED, REJECTED)
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO maintenance_quotations
		(id, request_id, vendor_user_id, amount_cents, estimated_days, scope_notes, status, reviewed_by_user_id, review_note, reviewed_at, created_at)
		VALUES
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1', '77777777-7777-4777-8777-777777777701', ?, 240000, 1, 'Replace brass hot-water angle valve, PTFE seal, and pressure-test vanity line.', 'PENDING', NULL, '', NULL, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2', '77777777-7777-4777-8777-777777777701', ?, 310000, 2, 'Full under-sink valve & braided hose replacement with waterproof silicone resealing.', 'PENDING', NULL, '', NULL, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa3', '77777777-7777-4777-8777-777777777704', ?, 450000, 2, 'Scrape damp patch, apply damp-proof primer, and 2 coats emulsion paint.', 'APPROVED', ?, 'Approved for immediate execution', ?, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa4', '77777777-7777-4777-8777-777777777706', ?, 350000, 1, 'Flush condensate drain line, chemical coil wash, and check refrigerant pressure.', 'APPROVED', ?, 'Approved; schedule with tenant', ?, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa5', '77777777-7777-4777-8777-777777777706', ?, 520000, 2, 'Full indoor/outdoor unit teardown and gas top-up.', 'REJECTED', ?, 'Higher quote; selected BreezeLine HVAC', ?, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa6', '77777777-7777-4777-8777-777777777713', ?, 180000, 1, 'Replace 40mm UPVC P-trap assembly and compression washer.', 'PENDING', NULL, '', NULL, ?),
		('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa7', '77777777-7777-4777-8777-777777777715', ?, 220000, 1, 'Supply and install heavy-duty UPVC slider rollers.', 'APPROVED', ?, 'Approved by Cedar Estates', ?, ?)`,
		Contractor1ID, now.Add(-3*time.Hour),
		Contractor4ID, now.Add(-2*time.Hour),
		Contractor1ID, Owner1ID, now.Add(-30*time.Hour), now.Add(-32*time.Hour),
		Contractor3ID, Owner1ID, now.Add(-20*time.Hour), now.Add(-22*time.Hour),
		Contractor2ID, Owner1ID, now.Add(-19*time.Hour), now.Add(-21*time.Hour),
		Contractor1ID, now.Add(-1*time.Hour),
		Contractor4ID, Owner2ID, now.Add(-80*time.Hour), now.Add(-84*time.Hour),
	); err != nil {
		return err
	}

	// Audit logs matching actual seeded state changes
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO maintenance_audit_logs
		(id, request_id, actor_user_id, from_status, to_status, note, is_internal, created_at)
		VALUES
		('77777777-7777-4777-8777-777777778001', '77777777-7777-4777-8777-777777777701', ?, '', 'OPEN', 'Tenant submitted bathroom leakage report', FALSE, ?),
		('77777777-7777-4777-8777-777777778002', '77777777-7777-4777-8777-777777777702', ?, 'OPEN', 'IN_PROGRESS', 'Assigned VoltCraft Electricals to inspect chimney motor', FALSE, ?),
		('77777777-7777-4777-8777-777777778003', '77777777-7777-4777-8777-777777777704', ?, 'IN_PROGRESS', 'RESOLVED', 'Wall repainted and inspected; owner verified completion', FALSE, ?),
		('77777777-7777-4777-8777-777777778004', '77777777-7777-4777-8777-777777777706', ?, 'OPEN', 'IN_PROGRESS', 'Approved BreezeLine HVAC quotation and scheduled visit', FALSE, ?),
		('77777777-7777-4777-8777-777777778005', '77777777-7777-4777-8777-777777777710', ?, 'OPEN', 'CANCELLED', 'Cancelled after tenant cleared aerator mesh', FALSE, ?),
		('77777777-7777-4777-8777-777777778006', '77777777-7777-4777-8777-777777777715', ?, 'IN_PROGRESS', 'RESOLVED', 'Slider rollers replaced and verified by owner', FALSE, ?)`,
		TenantDemoID, now.Add(-6*time.Hour),
		Owner1ID, now.Add(-4*time.Hour),
		Owner1ID, now.Add(-12*time.Hour),
		Owner1ID, now.Add(-18*time.Hour),
		"22222222-2222-4222-8222-222222222204", now.Add(-10*time.Hour),
		Owner2ID, now.Add(-48*time.Hour),
	); err != nil {
		return err
	}

	// Tenant-owner-contractor ticket comments
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO ticket_comments
		(id, request_id, author_user_id, body, created_at)
		VALUES
		('77777777-7777-4777-8777-777777779001', '77777777-7777-4777-8777-777777777701', ?, 'Water drips faster whenever the hot water line is pressurized. Available after 10 AM.', ?),
		('77777777-7777-4777-8777-777777779002', '77777777-7777-4777-8777-777777777701', ?, 'We have requested two plumber quotes and will assign a technician today.', ?),
		('77777777-7777-4777-8777-777777779003', '77777777-7777-4777-8777-777777777706', ?, 'Condensate line flush scheduled for tomorrow morning at 11:00 AM.', ?)`,
		TenantDemoID, now.Add(-5*time.Hour),
		Owner1ID, now.Add(-3*time.Hour),
		Contractor3ID, now.Add(-2*time.Hour),
	)
	return err
}
