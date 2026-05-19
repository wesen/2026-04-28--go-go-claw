package presets

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnsureUnderDirRejectsTraversal(t *testing.T) {
	root := t.TempDir()

	err := EnsureUnderDir(root, filepath.Join(root, "preset-runs", "run-1", "input.db"))
	require.NoError(t, err)

	err = EnsureUnderDir(root, filepath.Join(root, "..", "escape.db"))
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrUnsafePath))

	err = EnsureUnderDir(root, root)
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrUnsafePath))
}

func TestOpenGeneratedSQLiteCreatesSchemaAndSeedRows(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dbPath := filepath.Join(root, "preset-runs", "run-1", "input.db")

	db, err := OpenGeneratedSQLite(ctx, root, dbPath)
	require.NoError(t, err)
	defer db.Close()

	schema := DBSchema{
		Tables: []TableSpec{
			{
				Name: "customers",
				Columns: []ColumnSpec{
					{Name: "id", Type: "TEXT", PrimaryKey: true},
					{Name: "name", Type: "TEXT", Required: true},
					{Name: "risk_score", Type: "INTEGER"},
				},
			},
		},
		Indexes: []IndexSpec{{Name: "idx_customers_risk", Table: "customers", Columns: []string{"risk_score"}}},
	}
	require.NoError(t, ApplyDBSchema(ctx, db, schema))
	require.NoError(t, InsertRows(ctx, db, "customers", []SeedRow{
		{"id": "cust_1", "name": "Acme", "risk_score": 90},
		{"id": "cust_2", "name": "Globex", "risk_score": 15},
	}))

	tables, err := InspectTables(ctx, db)
	require.NoError(t, err)
	require.Len(t, tables, 1)
	require.Equal(t, "customers", tables[0].Name)
	require.Equal(t, []string{"id", "name", "risk_score"}, tables[0].Columns)

	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM customers`).Scan(&count))
	require.Equal(t, 2, count)
}

func TestApplyProvenanceSchema(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()

	require.NoError(t, ApplyProvenanceSchema(ctx, db))
	tables, err := InspectTables(ctx, db)
	require.NoError(t, err)

	byName := map[string][]string{}
	for _, table := range tables {
		byName[table.Name] = table.Columns
	}
	require.Equal(t, []string{"key", "value"}, byName["preset_metadata"])
	require.Equal(t, []string{"name", "value_json"}, byName["preset_parameters"])
	require.Equal(t, []string{"path", "role", "description"}, byName["preset_files"])
}

func TestApplyDBSchemaRejectsUnsafeIdentifiersAndTypes(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()

	err := ApplyDBSchema(ctx, db, DBSchema{Tables: []TableSpec{{
		Name:    "bad;drop",
		Columns: []ColumnSpec{{Name: "id", Type: "TEXT"}},
	}}})
	require.Error(t, err)

	err = ApplyDBSchema(ctx, db, DBSchema{Tables: []TableSpec{{
		Name:    "safe_table",
		Columns: []ColumnSpec{{Name: "id", Type: "TEXT NOT NULL; DROP TABLE safe_table"}},
	}}})
	require.Error(t, err)
}

func TestInsertRowsRejectsUnsafeColumnNames(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()
	require.NoError(t, ApplyDBSchema(ctx, db, DBSchema{Tables: []TableSpec{{Name: "items", Columns: []ColumnSpec{{Name: "id", Type: "TEXT"}}}}}))

	err := InsertRows(ctx, db, "items", []SeedRow{{"id); drop table items; --": "x"}})
	require.Error(t, err)
}

func openMemoryDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:?cache=shared&_pragma=foreign_keys(ON)")
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	return db
}
