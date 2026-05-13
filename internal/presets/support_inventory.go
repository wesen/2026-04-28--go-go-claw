package presets

import (
	"context"
	"database/sql"
)

func MaterializeSupportTriageInput(ctx context.Context, db *sql.DB, params map[string]any) error {
	if err := ApplyDBSchema(ctx, db, SupportTriagePreset().InputSchema); err != nil {
		return err
	}
	if err := InsertRows(ctx, db, "customers", []SeedRow{
		{"id": "cust_enterprise", "name": "Northstar Bank", "plan": "enterprise", "arr_cents": 24000000},
		{"id": "cust_growth", "name": "Pine Labs", "plan": "growth", "arr_cents": 4200000},
		{"id": "cust_free", "name": "Hobby Studio", "plan": "free", "arr_cents": 0},
	}); err != nil {
		return err
	}
	priorityOnly, _ := params["priority_customers_only"].(bool)
	tickets := []SeedRow{
		{"id": "ticket_outage", "customer_id": "cust_enterprise", "subject": "Production API returns 503", "body": "Checkout traffic is failing for all EU customers since 09:10 UTC.", "status": "new"},
		{"id": "ticket_duplicate", "customer_id": "cust_enterprise", "subject": "API 503 in EU", "body": "Same outage reported by a second team member.", "status": "new"},
		{"id": "ticket_billing", "customer_id": "cust_growth", "subject": "Invoice tax ID update", "body": "Please update VAT ID before next invoice.", "status": "open"},
		{"id": "ticket_howto", "customer_id": "cust_free", "subject": "How do I export CSV?", "body": "Looking for documentation for CSV export.", "status": "new"},
	}
	if priorityOnly {
		tickets = tickets[:3]
	}
	if err := InsertRows(ctx, db, "tickets", tickets); err != nil {
		return err
	}
	return InsertRows(ctx, db, "known_issues", []SeedRow{
		{"id": "issue_api_eu", "product_area": "api", "title": "EU edge 503 incident", "workaround": "Route critical customers to us-east endpoint until incident closes."},
		{"id": "issue_csv_docs", "product_area": "exports", "title": "CSV export docs moved", "workaround": "Send docs link /docs/export/csv."},
	})
}

func MaterializeInventoryReorderInput(ctx context.Context, db *sql.DB, params map[string]any) error {
	if err := ApplyDBSchema(ctx, db, InventoryReorderPreset().InputSchema); err != nil {
		return err
	}
	warehouse, _ := params["warehouse"].(string)
	if warehouse == "" {
		warehouse = "all"
	}
	if err := InsertRows(ctx, db, "products", []SeedRow{
		{"id": "prod_widget", "sku": "WID-001", "name": "Widget", "unit_cost_cents": 1200},
		{"id": "prod_gizmo", "sku": "GIZ-002", "name": "Gizmo", "unit_cost_cents": 3400},
		{"id": "prod_cable", "sku": "CAB-010", "name": "Cable Pack", "unit_cost_cents": 450},
	}); err != nil {
		return err
	}
	inventory := []SeedRow{
		{"product_id": "prod_widget", "warehouse_id": "east", "on_hand": 8, "reorder_point": 20},
		{"product_id": "prod_widget", "warehouse_id": "west", "on_hand": 42, "reorder_point": 20},
		{"product_id": "prod_gizmo", "warehouse_id": "east", "on_hand": 4, "reorder_point": 10},
		{"product_id": "prod_cable", "warehouse_id": "west", "on_hand": 150, "reorder_point": 80},
	}
	if warehouse == "east" || warehouse == "west" {
		filtered := inventory[:0]
		for _, row := range inventory {
			if row["warehouse_id"] == warehouse {
				filtered = append(filtered, row)
			}
		}
		inventory = filtered
	}
	if err := InsertRows(ctx, db, "inventory", inventory); err != nil {
		return err
	}
	return InsertRows(ctx, db, "sales_forecast", []SeedRow{
		{"product_id": "prod_widget", "warehouse_id": "east", "date": "2026-05-14", "expected_units": 9},
		{"product_id": "prod_widget", "warehouse_id": "west", "date": "2026-05-14", "expected_units": 5},
		{"product_id": "prod_gizmo", "warehouse_id": "east", "date": "2026-05-14", "expected_units": 3},
		{"product_id": "prod_cable", "warehouse_id": "west", "date": "2026-05-14", "expected_units": 12},
	})
}
