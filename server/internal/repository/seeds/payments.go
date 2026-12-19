package seeds

import (
	"context"
	"database/sql"
	"time"
)

func seedPayments(ctx context.Context, tx *sql.Tx, now time.Time) error {
	prev2Month := now.AddDate(0, -2, 0)
	prevMonth := now.AddDate(0, -1, 0)

	prev2Period := prev2Month.Format("2006-01")
	prevPeriod := prevMonth.Format("2006-01")
	currPeriod := now.Format("2006-01")

	prev2Due := time.Date(prev2Month.Year(), prev2Month.Month(), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	prevDue := time.Date(prevMonth.Year(), prevMonth.Month(), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	currDue := time.Date(now.Year(), now.Month(), 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	overdueDue := now.AddDate(0, 0, -6).Format("2006-01-02")

	paymentSeeds := []struct {
		id, leaseID, propID, unitID, tenantID, period, dueDate, status, method, ref, notes string
		expected, paid                                                                     int64
		paidAt                                                                             any
	}{
		// Two months ago (settled history)
		{"66666666-6666-4666-8666-666666666600", "55555555-5555-4555-8555-555555555501", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, prev2Period, prev2Due, "PAID", "UPI", "DEMO-UPI-WC201-M2", "DEMO: Settled monthly rent", 3200000, 3200000, prev2Month},
		{"66666666-6666-4666-8666-666666666607", "55555555-5555-4555-8555-555555555502", PropWillowID, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", prev2Period, prev2Due, "PAID", "NEFT", "DEMO-NEFT-WC101-M2", "DEMO: Settled monthly rent", 2800000, 2800000, prev2Month},
		{"66666666-6666-4666-8666-666666666608", "55555555-5555-4555-8555-555555555512", PropCedarID, "44444444-4444-4444-8444-444444444501", "22222222-2222-4222-8222-222222222212", prev2Period, prev2Due, "PAID", "UPI", "DEMO-UPI-CG1-M2", "DEMO: Settled monthly rent", 3000000, 3000000, prev2Month},

		// Previous month
		{"66666666-6666-4666-8666-666666666601", "55555555-5555-4555-8555-555555555501", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, prevPeriod, prevDue, "PAID", "UPI", "DEMO-UPI-WC201-M1", "DEMO: Settled monthly rent", 3200000, 3200000, prevMonth},
		{"66666666-6666-4666-8666-666666666609", "55555555-5555-4555-8555-555555555503", PropWillowID, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", prevPeriod, prevDue, "PAID", "BANK_TRANSFER", "DEMO-IMPS-WC102-M1", "DEMO: Settled monthly rent", 2850000, 2850000, prevMonth},
		{"66666666-6666-4666-8666-666666666610", "55555555-5555-4555-8555-555555555510", PropOakwoodID, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", prevPeriod, prevDue, "PAID", "NEFT", "DEMO-NEFT-OWA1-M1", "DEMO: Settled monthly rent", 4500000, 4500000, prevMonth},
		{"66666666-6666-4666-8666-666666666611", "55555555-5555-4555-8555-555555555512", PropCedarID, "44444444-4444-4444-8444-444444444501", "22222222-2222-4222-8222-222222222212", prevPeriod, prevDue, "PAID", "UPI", "DEMO-UPI-CG1-M1", "DEMO: Settled monthly rent", 3000000, 3000000, prevMonth},
		{"66666666-6666-4666-8666-666666666612", "55555555-5555-4555-8555-555555555513", PropCedarID, "44444444-4444-4444-8444-444444444502", "22222222-2222-4222-8222-222222222213", prevPeriod, prevDue, "PAID", "UPI", "DEMO-UPI-CG2-M1", "DEMO: Settled monthly rent", 2200000, 2200000, prevMonth},

		// Current billing period (mix of PAID, DUE, OVERDUE, PARTIALLY_PAID)
		{"66666666-6666-4666-8666-666666666602", "55555555-5555-4555-8555-555555555501", PropWillowID, "44444444-4444-4444-8444-444444444201", TenantDemoID, currPeriod, currDue, "DUE", "", "", "DEMO: Current month rent due", 3200000, 0, nil},
		{"66666666-6666-4666-8666-666666666603", "55555555-5555-4555-8555-555555555502", PropWillowID, "44444444-4444-4444-8444-444444444101", "22222222-2222-4222-8222-222222222202", currPeriod, currDue, "PAID", "NEFT", "DEMO-NEFT-WC101-CURR", "DEMO: Paid via NEFT", 2800000, 2800000, now},
		{"66666666-6666-4666-8666-666666666604", "55555555-5555-4555-8555-555555555503", PropWillowID, "44444444-4444-4444-8444-444444444102", "22222222-2222-4222-8222-222222222203", currPeriod, overdueDue, "OVERDUE", "", "", "DEMO: Past due date", 2850000, 0, nil},
		{"66666666-6666-4666-8666-666666666605", "55555555-5555-4555-8555-555555555507", PropWillowID, "44444444-4444-4444-8444-444444444301", "22222222-2222-4222-8222-222222222207", currPeriod, currDue, "PARTIALLY_PAID", "UPI", "DEMO-UPI-WC301-PART", "DEMO: Partial installment received", 3800000, 2000000, now},
		{"66666666-6666-4666-8666-666666666606", "55555555-5555-4555-8555-555555555510", PropOakwoodID, "44444444-4444-4444-8444-444444444401", "22222222-2222-4222-8222-222222222210", currPeriod, currDue, "PAID", "BANK_TRANSFER", "DEMO-IMPS-OWA1-CURR", "DEMO: Paid via IMPS", 4500000, 4500000, now},
		{"66666666-6666-4666-8666-666666666613", "55555555-5555-4555-8555-555555555511", PropOakwoodID, "44444444-4444-4444-8444-444444444403", "22222222-2222-4222-8222-222222222211", currPeriod, currDue, "DUE", "", "", "DEMO: Current month rent due", 4800000, 0, nil},
		{"66666666-6666-4666-8666-666666666614", "55555555-5555-4555-8555-555555555512", PropCedarID, "44444444-4444-4444-8444-444444444501", "22222222-2222-4222-8222-222222222212", currPeriod, currDue, "PAID", "UPI", "DEMO-UPI-CG1-CURR", "DEMO: Paid via UPI", 3000000, 3000000, now},
		{"66666666-6666-4666-8666-666666666615", "55555555-5555-4555-8555-555555555513", PropCedarID, "44444444-4444-4444-8444-444444444502", "22222222-2222-4222-8222-222222222213", currPeriod, overdueDue, "OVERDUE", "", "", "DEMO: Past due date", 2200000, 0, nil},
		{"66666666-6666-4666-8666-666666666616", "55555555-5555-4555-8555-555555555514", PropCedarID, "44444444-4444-4444-8444-444444444503", "22222222-2222-4222-8222-222222222214", currPeriod, currDue, "PARTIALLY_PAID", "NEFT", "DEMO-NEFT-CF1-PART", "DEMO: Partial NEFT transfer", 3900000, 2500000, now},
	}

	for _, p := range paymentSeeds {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO rent_payments
			(id, lease_id, property_id, unit_id, tenant_user_id, billing_period, due_date, expected_cents, paid_cents, status, payment_method, reference_code, notes, paid_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.id, p.leaseID, p.propID, p.unitID, p.tenantID, p.period, p.dueDate, p.expected, p.paid, p.status, p.method, p.ref, p.notes, p.paidAt, now, now); err != nil {
			return err
		}
	}
	return nil
}
