package presets

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaterializeInvoiceAuditInputSeedsEdgeCases(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()

	params, err := InvoiceAuditPreset().ValidateParameters(map[string]any{"minimum_amount_cents": 75000})
	require.NoError(t, err)
	require.NoError(t, MaterializeInvoiceAuditInput(ctx, db, params))

	assertCount(t, db, "customers", 5)
	assertCount(t, db, "contacts", 6)
	assertCount(t, db, "invoices", 6)
	assertCount(t, db, "payments", 2)
	assertCount(t, db, "notes", 4)

	var amount int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT amount_cents FROM invoices WHERE id='inv_acme_overdue_high'`).Scan(&amount))
	require.Equal(t, int64(100000), amount)

	var below int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT amount_cents FROM invoices WHERE id='inv_globex_below'`).Scan(&below))
	require.Equal(t, int64(74000), below)

	var disputed string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT dispute_reason FROM invoices WHERE id='inv_umbrella_disputed'`).Scan(&disputed))
	require.Equal(t, "PO mismatch", disputed)

	var primaryContacts int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM contacts WHERE customer_id='cust_no_primary' AND is_primary=1`).Scan(&primaryContacts))
	require.Equal(t, 0, primaryContacts)

	var highRiskNotes int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM notes WHERE customer_id='cust_acme' AND body LIKE '%High-risk%'`).Scan(&highRiskNotes))
	require.Equal(t, 1, highRiskNotes)
}

func assertCount(t *testing.T, db *sql.DB, table string, expected int) {
	t.Helper()
	var count int
	require.NoError(t, db.QueryRowContext(context.Background(), fmt.Sprintf("SELECT count(*) FROM %s", table)).Scan(&count))
	require.Equal(t, expected, count)
}
