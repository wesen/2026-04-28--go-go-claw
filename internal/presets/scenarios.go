package presets

func InvoiceAuditPreset() Preset {
	min := 0.0
	return Preset{
		ID:            "invoice-audit-v1",
		Version:       "1.0.0",
		Title:         "Invoice Audit",
		Summary:       "Find overdue invoices, prioritize high-value accounts, and draft next collection actions.",
		Category:      "finance",
		Difficulty:    DifficultyMedium,
		EstimatedRows: 250,
		Tags:          []string{"finance", "collections", "sqlite"},
		Parameters: []ParameterSpec{
			{
				Name:        "task",
				Label:       "Task",
				Type:        ParameterTypeTextarea,
				Required:    true,
				Default:     "Find overdue invoices above $500 and draft next actions for account managers.",
				Help:        "Describe what the agent should do with the invoice/customer data.",
				Placeholder: "Find overdue invoices above $500...",
			},
			{
				Name:     "minimum_amount_cents",
				Label:    "Minimum amount (cents)",
				Type:     ParameterTypeNumber,
				Required: true,
				Default:  50000,
				Help:     "Ignore open invoices below this amount.",
				Min:      &min,
			},
			{
				Name:    "include_email_drafts",
				Label:   "Include email drafts",
				Type:    ParameterTypeBoolean,
				Default: true,
				Help:    "When enabled, ask the agent to write email_drafts rows.",
			},
			{
				Name:     "tone",
				Label:    "Tone",
				Type:     ParameterTypeSelect,
				Required: true,
				Default:  "professional",
				Options: []ParameterOption{
					{Value: "professional", Label: "Professional"},
					{Value: "friendly", Label: "Friendly"},
					{Value: "firm", Label: "Firm"},
				},
			},
			{
				Name:     "today",
				Label:    "Today",
				Type:     ParameterTypeDate,
				Required: true,
				Default:  "2026-05-13",
				Help:     "Anchor date for overdue calculations.",
			},
		},
		InputSchema: DBSchema{Tables: []TableSpec{
			{Name: "customers", Purpose: "Accounts with risk and account-management context.", EstimatedRows: 25, Columns: []ColumnSpec{
				{Name: "id", Type: "TEXT", PrimaryKey: true},
				{Name: "name", Type: "TEXT", Required: true},
				{Name: "segment", Type: "TEXT", Description: "smb | midmarket | enterprise"},
				{Name: "account_manager", Type: "TEXT"},
				{Name: "risk_level", Type: "TEXT", Description: "low | medium | high"},
				{Name: "preferred_contact_method", Type: "TEXT"},
			}},
			{Name: "contacts", Purpose: "People to contact for collection actions.", EstimatedRows: 40, Columns: []ColumnSpec{
				{Name: "id", Type: "TEXT", PrimaryKey: true},
				{Name: "customer_id", Type: "TEXT", Required: true, References: "customers.id"},
				{Name: "name", Type: "TEXT"},
				{Name: "email", Type: "TEXT"},
				{Name: "role", Type: "TEXT"},
				{Name: "is_primary", Type: "BOOLEAN"},
			}},
			{Name: "invoices", Purpose: "Open, paid, disputed, and overdue invoices.", EstimatedRows: 120, Columns: []ColumnSpec{
				{Name: "id", Type: "TEXT", PrimaryKey: true},
				{Name: "customer_id", Type: "TEXT", Required: true, References: "customers.id"},
				{Name: "invoice_number", Type: "TEXT", Required: true},
				{Name: "amount_cents", Type: "INTEGER", Required: true},
				{Name: "currency", Type: "TEXT", Required: true},
				{Name: "issued_on", Type: "TEXT"},
				{Name: "due_on", Type: "TEXT"},
				{Name: "paid_on", Type: "TEXT"},
				{Name: "status", Type: "TEXT", Required: true},
				{Name: "dispute_reason", Type: "TEXT"},
			}},
			{Name: "payments", Purpose: "Partial and complete payments against invoices.", EstimatedRows: 60, Columns: []ColumnSpec{
				{Name: "id", Type: "TEXT", PrimaryKey: true},
				{Name: "invoice_id", Type: "TEXT", References: "invoices.id"},
				{Name: "paid_on", Type: "TEXT"},
				{Name: "amount_cents", Type: "INTEGER"},
				{Name: "method", Type: "TEXT"},
			}},
			{Name: "notes", Purpose: "Account-manager context and collection history.", EstimatedRows: 80, Columns: []ColumnSpec{
				{Name: "id", Type: "TEXT", PrimaryKey: true},
				{Name: "customer_id", Type: "TEXT", References: "customers.id"},
				{Name: "created_at", Type: "TEXT"},
				{Name: "author", Type: "TEXT"},
				{Name: "body", Type: "TEXT"},
			}},
		}},
		OutputSchema: invoiceOutputSchema(),
		PromptTemplate: `You are working with /data/input.db and /data/output.db.

Mission:
{{ .Params.task }}

Use the input database tables customers, contacts, invoices, payments, and notes.
Write structured results to output tables findings, recommended_actions, email_drafts, and agent_notes.

Parameters:
- minimum_amount_cents = {{ .Params.minimum_amount_cents }}
- include_email_drafts = {{ .Params.include_email_drafts }}
- tone = {{ .Params.tone }}
- today = {{ .Params.today }}
`,
	}
}

func SupportTriagePreset() Preset {
	return Preset{
		ID:            "support-triage-v1",
		Version:       "0.1.0",
		Title:         "Support Ticket Triage",
		Summary:       "Classify support tickets, group duplicates, identify escalations, and draft first responses.",
		Category:      "support",
		Difficulty:    DifficultyMedium,
		EstimatedRows: 180,
		Tags:          []string{"support", "triage"},
		Parameters: []ParameterSpec{
			{Name: "task", Label: "Task", Type: ParameterTypeTextarea, Required: true, Default: "Triage new tickets and draft replies."},
			{Name: "sla_hours", Label: "SLA hours", Type: ParameterTypeNumber, Required: true, Default: 24},
			{Name: "priority_customers_only", Label: "Priority customers only", Type: ParameterTypeBoolean, Default: false},
			{Name: "reply_tone", Label: "Reply tone", Type: ParameterTypeSelect, Required: true, Default: "empathetic", Options: []ParameterOption{{Value: "empathetic", Label: "Empathetic"}, {Value: "concise", Label: "Concise"}, {Value: "technical", Label: "Technical"}}},
		},
		InputSchema: DBSchema{Tables: []TableSpec{
			{Name: "customers", EstimatedRows: 12, Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "name", Type: "TEXT"}, {Name: "plan", Type: "TEXT"}, {Name: "arr_cents", Type: "INTEGER"}}},
			{Name: "tickets", EstimatedRows: 48, Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "customer_id", Type: "TEXT", References: "customers.id"}, {Name: "subject", Type: "TEXT"}, {Name: "body", Type: "TEXT"}, {Name: "status", Type: "TEXT"}}},
			{Name: "known_issues", EstimatedRows: 6, Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "product_area", Type: "TEXT"}, {Name: "title", Type: "TEXT"}, {Name: "workaround", Type: "TEXT"}}},
		}},
		OutputSchema: DBSchema{Tables: []TableSpec{
			{Name: "triage_items", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "ticket_id", Type: "TEXT"}, {Name: "priority", Type: "TEXT"}, {Name: "category", Type: "TEXT"}, {Name: "reason", Type: "TEXT"}}},
			{Name: "escalations", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "ticket_id", Type: "TEXT"}, {Name: "severity", Type: "TEXT"}, {Name: "explanation", Type: "TEXT"}}},
			{Name: "draft_replies", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "ticket_id", Type: "TEXT"}, {Name: "subject", Type: "TEXT"}, {Name: "body", Type: "TEXT"}}},
		}},
		PromptTemplate: "Triage support tickets in /data/input.db and write structured results to /data/output.db.",
	}
}

func InventoryReorderPreset() Preset {
	return Preset{
		ID:            "inventory-reorder-v1",
		Version:       "0.1.0",
		Title:         "Inventory Reorder Planner",
		Summary:       "Identify products at risk of stockout and draft purchase orders under budget constraints.",
		Category:      "operations",
		Difficulty:    DifficultyMedium,
		EstimatedRows: 1400,
		Tags:          []string{"inventory", "operations"},
		Parameters: []ParameterSpec{
			{Name: "task", Label: "Task", Type: ParameterTypeTextarea, Required: true, Default: "Create reorder recommendations for the next 14 days."},
			{Name: "planning_horizon_days", Label: "Planning horizon", Type: ParameterTypeNumber, Required: true, Default: 14},
			{Name: "warehouse", Label: "Warehouse", Type: ParameterTypeSelect, Required: true, Default: "all", Options: []ParameterOption{{Value: "all", Label: "All"}, {Value: "east", Label: "East"}, {Value: "west", Label: "West"}}},
			{Name: "prefer_primary_supplier", Label: "Prefer primary suppliers", Type: ParameterTypeBoolean, Default: true},
		},
		InputSchema: DBSchema{Tables: []TableSpec{
			{Name: "products", EstimatedRows: 75, Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "sku", Type: "TEXT"}, {Name: "name", Type: "TEXT"}, {Name: "unit_cost_cents", Type: "INTEGER"}}},
			{Name: "inventory", EstimatedRows: 225, Columns: []ColumnSpec{{Name: "product_id", Type: "TEXT", References: "products.id"}, {Name: "warehouse_id", Type: "TEXT"}, {Name: "on_hand", Type: "INTEGER"}, {Name: "reorder_point", Type: "INTEGER"}}},
			{Name: "sales_forecast", EstimatedRows: 1050, Columns: []ColumnSpec{{Name: "product_id", Type: "TEXT"}, {Name: "warehouse_id", Type: "TEXT"}, {Name: "date", Type: "TEXT"}, {Name: "expected_units", Type: "INTEGER"}}},
		}},
		OutputSchema: DBSchema{Tables: []TableSpec{
			{Name: "stockout_risks", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "product_id", Type: "TEXT"}, {Name: "warehouse_id", Type: "TEXT"}, {Name: "risk_level", Type: "TEXT"}, {Name: "explanation", Type: "TEXT"}}},
			{Name: "purchase_orders", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "supplier_id", Type: "TEXT"}, {Name: "warehouse_id", Type: "TEXT"}, {Name: "total_cents", Type: "INTEGER"}, {Name: "rationale", Type: "TEXT"}}},
			{Name: "purchase_order_lines", Columns: []ColumnSpec{{Name: "id", Type: "TEXT", PrimaryKey: true}, {Name: "purchase_order_id", Type: "TEXT"}, {Name: "product_id", Type: "TEXT"}, {Name: "quantity", Type: "INTEGER"}}},
		}},
		PromptTemplate: "Plan inventory reorders from /data/input.db and write draft purchase orders to /data/output.db.",
	}
}

func invoiceOutputSchema() DBSchema {
	return DBSchema{Tables: []TableSpec{
		{Name: "findings", Purpose: "Prioritized invoice/customer findings.", Columns: []ColumnSpec{
			{Name: "id", Type: "TEXT", PrimaryKey: true},
			{Name: "run_id", Type: "TEXT"},
			{Name: "severity", Type: "TEXT"},
			{Name: "customer_id", Type: "TEXT"},
			{Name: "invoice_id", Type: "TEXT"},
			{Name: "title", Type: "TEXT"},
			{Name: "explanation", Type: "TEXT"},
			{Name: "evidence_json", Type: "TEXT"},
		}},
		{Name: "recommended_actions", Purpose: "Next actions for each finding.", Columns: []ColumnSpec{
			{Name: "id", Type: "TEXT", PrimaryKey: true},
			{Name: "finding_id", Type: "TEXT", References: "findings.id"},
			{Name: "action_type", Type: "TEXT"},
			{Name: "priority", Type: "INTEGER"},
			{Name: "due_on", Type: "TEXT"},
			{Name: "owner", Type: "TEXT"},
			{Name: "action_text", Type: "TEXT"},
		}},
		{Name: "email_drafts", Purpose: "Optional customer email drafts.", Columns: []ColumnSpec{
			{Name: "id", Type: "TEXT", PrimaryKey: true},
			{Name: "action_id", Type: "TEXT", References: "recommended_actions.id"},
			{Name: "to_email", Type: "TEXT"},
			{Name: "subject", Type: "TEXT"},
			{Name: "body", Type: "TEXT"},
			{Name: "tone", Type: "TEXT"},
		}},
		{Name: "agent_notes", Purpose: "Freeform agent notes and caveats.", Columns: []ColumnSpec{
			{Name: "id", Type: "TEXT", PrimaryKey: true},
			{Name: "run_id", Type: "TEXT"},
			{Name: "note_type", Type: "TEXT"},
			{Name: "body", Type: "TEXT"},
		}},
	}}
}
