package seeds

import (
	"context"
	"database/sql"
	"time"
)

func seedNotifications(ctx context.Context, tx *sql.Tx, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO notifications
		(id, user_id, kind, title, body, is_read, created_at)
		VALUES
		('99999999-9999-4999-8999-999999999901', ?, 'MAINTENANCE', 'High-priority plumbing issue in Unit 201', 'Ananya Deshmukh reported: Bathroom water leakage.', FALSE, ?),
		('99999999-9999-4999-8999-999999999902', ?, 'INSPECTION', 'Unit 301 flagged NEEDS_REPAIR', 'Bedroom electrical issue requires electrician dispatch.', FALSE, ?),
		('99999999-9999-4999-8999-999999999903', ?, 'VENDOR', '2 competing quotations received', 'Apex Plumbing & Crestline Civil submitted quotes for Unit 201 leakage.', FALSE, ?),
		('99999999-9999-4999-8999-999999999904', ?, 'PAYMENT', 'Overdue rent alert: Unit 102', 'Priya Nair rent payment (₹28,500) is past its due date.', FALSE, ?),
		('99999999-9999-4999-8999-999999999905', ?, 'PAYMENT', 'Monthly rent statement due', 'Willow Creek Residences Unit 201 rent (₹32,000) is due.', FALSE, ?),
		('99999999-9999-4999-8999-999999999906', ?, 'MAINTENANCE', 'Living room paint damage verified', 'Your maintenance request was marked RESOLVED and verified.', TRUE, ?),
		('99999999-9999-4999-8999-999999999907', ?, 'VENDOR', 'Assigned: Kitchen P-trap joint leak', 'Cedar Grove Apartments Unit G1 awaiting quotation review.', FALSE, ?),
		('99999999-9999-4999-8999-999999999908', ?, 'VENDOR', 'Quotation approved for Unit 202 HVAC', 'BreezeLine HVAC Services approved for split AC drain servicing.', FALSE, ?),
		('99999999-9999-4999-8999-999999999909', ?, 'MAINTENANCE', 'Urgent kitchen leak in Cedar Grove G1', 'Aarav Sengupta reported an urgent under-sink P-trap leak.', FALSE, ?)`,
		Owner1ID, now,
		Owner1ID, now.Add(-1*time.Hour),
		Owner1ID, now.Add(-2*time.Hour),
		Owner1ID, now.Add(-3*time.Hour),
		TenantDemoID, now,
		TenantDemoID, now.Add(-24*time.Hour),
		Contractor1ID, now.Add(-1*time.Hour),
		Contractor3ID, now.Add(-20*time.Hour),
		Owner2ID, now,
	)
	return err
}
