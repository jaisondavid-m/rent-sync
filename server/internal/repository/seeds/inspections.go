package seeds

import (
	"context"
	"database/sql"
	"time"
)

func seedInspections(ctx context.Context, tx *sql.Tx, now time.Time) error {
	// Human-entered property inspections (GOOD=100, FAIR=65, NEEDS_REPAIR=25)
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO inspections
		(id, property_id, unit_id, inspector_user_id, overall_rating, health_score, notes, inspected_at, created_at)
		VALUES
		('88888888-8888-4888-8888-888888888801', ?, '44444444-4444-4444-8444-444444444201', ?, 'FAIR', 63, 'Bathroom valve defect flagged for urgent plumbing follow-up.', ?, ?),
		('88888888-8888-4888-8888-888888888802', ?, '44444444-4444-4444-8444-444444444101', ?, 'GOOD', 100, 'Unit in excellent condition during quarterly walkthrough.', ?, ?),
		('88888888-8888-4888-8888-888888888803', ?, '44444444-4444-4444-8444-444444444301', ?, 'NEEDS_REPAIR', 45, 'Primary bedroom MCB tripping requires electrician inspection.', ?, ?),
		('88888888-8888-4888-8888-888888888804', ?, '44444444-4444-4444-8444-444444444303', ?, 'FAIR', 63, 'Guest bedroom lintel hairline crack logged for Crestline Civil.', ?, ?),
		('88888888-8888-4888-8888-888888888805', ?, '44444444-4444-4444-8444-444444444401', ?, 'GOOD', 83, 'Courtyard gate repaired and verified; minor shower diverter stiffness.', ?, ?),
		('88888888-8888-4888-8888-888888888806', ?, '44444444-4444-4444-8444-444444444501', ?, 'NEEDS_REPAIR', 63, 'Under-sink P-trap leak in kitchen requires immediate plumbing fix.', ?, ?)`,
		PropWillowID, Owner1ID, now.Add(-12*time.Hour), now,
		PropWillowID, Owner1ID, now.Add(-48*time.Hour), now,
		PropWillowID, Owner1ID, now.Add(-2*time.Hour), now,
		PropWillowID, Owner1ID, now.Add(-18*time.Hour), now,
		PropOakwoodID, Owner1ID, now.Add(-24*time.Hour), now,
		PropCedarID, Owner2ID, now.Add(-4*time.Hour), now,
	); err != nil {
		return err
	}

	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO inspection_items
		(id, inspection_id, room_area, rating, notes, defect_detected)
		VALUES
		('88888888-8888-4888-8888-888888888901', '88888888-8888-4888-8888-888888888801', 'Bathroom', 'NEEDS_REPAIR', 'Angle valve seepage behind vanity', TRUE),
		('88888888-8888-4888-8888-888888888902', '88888888-8888-4888-8888-888888888801', 'Living Room', 'GOOD', 'Freshly repainted and dry', FALSE),
		('88888888-8888-4888-8888-888888888903', '88888888-8888-4888-8888-888888888802', 'Kitchen', 'GOOD', 'All fittings dry and secure', FALSE),
		('88888888-8888-4888-8888-888888888904', '88888888-8888-4888-8888-888888888803', 'Bedroom', 'NEEDS_REPAIR', '16A AC socket tripping MCB', TRUE),
		('88888888-8888-4888-8888-888888888905', '88888888-8888-4888-8888-888888888803', 'Bathroom', 'FAIR', 'Minor grout wear', FALSE),
		('88888888-8888-4888-8888-888888888906', '88888888-8888-4888-8888-888888888804', 'Bedroom', 'NEEDS_REPAIR', 'Hairline plaster crack above window lintel', TRUE),
		('88888888-8888-4888-8888-888888888907', '88888888-8888-4888-8888-888888888804', 'Living Room', 'GOOD', 'Flooring and walls clean', FALSE),
		('88888888-8888-4888-8888-888888888908', '88888888-8888-4888-8888-888888888805', 'Exterior / Common', 'GOOD', 'Courtyard gate re-aligned and painted', FALSE),
		('88888888-8888-4888-8888-888888888909', '88888888-8888-4888-8888-888888888805', 'Bathroom', 'FAIR', 'Shower diverter knob slightly stiff', FALSE),
		('88888888-8888-4888-8888-888888888910', '88888888-8888-4888-8888-888888888806', 'Kitchen', 'NEEDS_REPAIR', 'P-trap joint leak under sink', TRUE),
		('88888888-8888-4888-8888-888888888911', '88888888-8888-4888-8888-888888888806', 'Living Room', 'GOOD', 'No dampness or cracks', FALSE)`)
	return err
}
