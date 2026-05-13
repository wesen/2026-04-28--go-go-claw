package presets

import (
	"context"
	"database/sql"
	"fmt"
)

func MaterializeInvoiceAuditInput(ctx context.Context, db *sql.DB, params map[string]any) error {
	if err := ApplyDBSchema(ctx, db, InvoiceAuditPreset().InputSchema); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "customers", invoiceCustomerRows()); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "contacts", invoiceContactRows()); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "invoices", invoiceRows(params)); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "payments", invoicePaymentRows()); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "notes", invoiceNoteRows(params)); err != nil {
		return err
	}
	return nil
}

func invoiceCustomerRows() []SeedRow {
	return []SeedRow{
		{"id": "cust_acme", "name": "Acme Manufacturing", "segment": "enterprise", "account_manager": "Mira Patel", "risk_level": "high", "preferred_contact_method": "email"},
		{"id": "cust_globex", "name": "Globex Retail", "segment": "midmarket", "account_manager": "Owen Lee", "risk_level": "medium", "preferred_contact_method": "phone"},
		{"id": "cust_initech", "name": "Initech Labs", "segment": "smb", "account_manager": "Mira Patel", "risk_level": "low", "preferred_contact_method": "email"},
		{"id": "cust_umbrella", "name": "Umbrella Health", "segment": "enterprise", "account_manager": "Sofia Chen", "risk_level": "high", "preferred_contact_method": "email"},
		{"id": "cust_no_primary", "name": "No Primary Contact LLC", "segment": "smb", "account_manager": "Owen Lee", "risk_level": "medium", "preferred_contact_method": "email"},
	}
}

func invoiceContactRows() []SeedRow {
	return []SeedRow{
		{"id": "contact_acme_ap", "customer_id": "cust_acme", "name": "Ada Brooks", "email": "ada.ap@acme.example", "role": "AP Manager", "is_primary": true},
		{"id": "contact_acme_cfo", "customer_id": "cust_acme", "name": "Grace Lin", "email": "grace.cfo@acme.example", "role": "CFO", "is_primary": false},
		{"id": "contact_globex_ap", "customer_id": "cust_globex", "name": "Ben Ortiz", "email": "ben.ap@globex.example", "role": "AP Lead", "is_primary": true},
		{"id": "contact_initech_ops", "customer_id": "cust_initech", "name": "Priya Shah", "email": "priya.ops@initech.example", "role": "Operations", "is_primary": true},
		{"id": "contact_umbrella_ap", "customer_id": "cust_umbrella", "name": "Nora West", "email": "nora.ap@umbrella.example", "role": "AP Manager", "is_primary": true},
		{"id": "contact_no_primary_alt", "customer_id": "cust_no_primary", "name": "Taylor Moss", "email": "taylor@example.invalid", "role": "Office", "is_primary": false},
	}
}

func invoiceRows(params map[string]any) []SeedRow {
	threshold := int64(50000)
	if v, ok := params["minimum_amount_cents"].(int64); ok {
		threshold = v
	}
	below := threshold - 1000
	if below < 1000 {
		below = 1000
	}
	return []SeedRow{
		{"id": "inv_acme_overdue_high", "customer_id": "cust_acme", "invoice_number": "AC-2026-001", "amount_cents": threshold + 25000, "currency": "USD", "issued_on": "2026-03-01", "due_on": "2026-03-31", "paid_on": nil, "status": "open", "dispute_reason": nil},
		{"id": "inv_acme_paid", "customer_id": "cust_acme", "invoice_number": "AC-2026-000", "amount_cents": 125000, "currency": "USD", "issued_on": "2026-02-01", "due_on": "2026-03-02", "paid_on": "2026-02-27", "status": "paid", "dispute_reason": nil},
		{"id": "inv_globex_below", "customer_id": "cust_globex", "invoice_number": "GX-2026-014", "amount_cents": below, "currency": "USD", "issued_on": "2026-03-10", "due_on": "2026-04-09", "paid_on": nil, "status": "open", "dispute_reason": nil},
		{"id": "inv_umbrella_disputed", "customer_id": "cust_umbrella", "invoice_number": "UM-2026-099", "amount_cents": threshold + 90000, "currency": "USD", "issued_on": "2026-02-15", "due_on": "2026-03-16", "paid_on": nil, "status": "disputed", "dispute_reason": "PO mismatch"},
		{"id": "inv_no_primary_overdue", "customer_id": "cust_no_primary", "invoice_number": "NP-2026-007", "amount_cents": threshold + 15000, "currency": "USD", "issued_on": "2026-03-20", "due_on": "2026-04-19", "paid_on": nil, "status": "open", "dispute_reason": nil},
		{"id": "inv_initech_current", "customer_id": "cust_initech", "invoice_number": "IN-2026-044", "amount_cents": 99000, "currency": "USD", "issued_on": "2026-05-01", "due_on": "2026-05-31", "paid_on": nil, "status": "open", "dispute_reason": nil},
	}
}

func invoicePaymentRows() []SeedRow {
	return []SeedRow{
		{"id": "pay_acme_paid", "invoice_id": "inv_acme_paid", "paid_on": "2026-02-27", "amount_cents": 125000, "method": "ach"},
		{"id": "pay_umbrella_partial", "invoice_id": "inv_umbrella_disputed", "paid_on": "2026-03-10", "amount_cents": 25000, "method": "wire"},
	}
}

func invoiceNoteRows(params map[string]any) []SeedRow {
	threshold := params["minimum_amount_cents"]
	return []SeedRow{
		{"id": "note_acme_risk", "customer_id": "cust_acme", "created_at": "2026-04-25T15:04:00Z", "author": "Mira Patel", "body": fmt.Sprintf("High-risk customer. Prioritize invoices above threshold %v cents and involve CFO if no response.", threshold)},
		{"id": "note_umbrella_dispute", "customer_id": "cust_umbrella", "created_at": "2026-04-20T11:15:00Z", "author": "Sofia Chen", "body": "Customer disputes latest invoice because purchase order references old services bundle."},
		{"id": "note_no_primary", "customer_id": "cust_no_primary", "created_at": "2026-05-01T09:00:00Z", "author": "Owen Lee", "body": "No primary contact is configured. Ask sales ops to verify billing contact before escalation."},
		{"id": "note_globex", "customer_id": "cust_globex", "created_at": "2026-05-03T14:45:00Z", "author": "Owen Lee", "body": "Generally responsive, prefer phone before sending formal notice."},
	}
}
