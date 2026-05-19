package presets

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

type SeedRow map[string]any

type TableInfo struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

func OpenGeneratedSQLite(ctx context.Context, runsDir, dbPath string) (*sql.DB, error) {
	if err := EnsureUnderDir(runsDir, dbPath); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func EnsureUnderDir(root, target string) error {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(target) == "" {
		return fmt.Errorf("%w: root and target paths are required", ErrUnsafePath)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("%w: resolve root: %v", ErrUnsafePath, err)
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("%w: resolve target: %v", ErrUnsafePath, err)
	}
	rel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return fmt.Errorf("%w: compare paths: %v", ErrUnsafePath, err)
	}
	if rel == "." || rel == "" || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: %s is outside %s", ErrUnsafePath, targetAbs, rootAbs)
	}
	return nil
}

func ApplyDBSchema(ctx context.Context, db *sql.DB, schema DBSchema) error {
	for _, table := range schema.Tables {
		if err := createTable(ctx, db, table); err != nil {
			return err
		}
	}
	for _, index := range schema.Indexes {
		if err := createIndex(ctx, db, index.Table, index); err != nil {
			return err
		}
	}
	for _, view := range schema.Views {
		return fmt.Errorf("view generation is not supported for generated preset schemas: %s", view.Name)
	}
	return nil
}

func ApplyProvenanceSchema(ctx context.Context, db *sql.DB) error {
	provenance := DBSchema{Tables: []TableSpec{
		{Name: "preset_metadata", Columns: []ColumnSpec{
			{Name: "key", Type: "TEXT", PrimaryKey: true},
			{Name: "value", Type: "TEXT", Required: true},
		}},
		{Name: "preset_parameters", Columns: []ColumnSpec{
			{Name: "name", Type: "TEXT", PrimaryKey: true},
			{Name: "value_json", Type: "TEXT", Required: true},
		}},
		{Name: "preset_files", Columns: []ColumnSpec{
			{Name: "path", Type: "TEXT", PrimaryKey: true},
			{Name: "role", Type: "TEXT", Required: true},
			{Name: "description", Type: "TEXT"},
		}},
	}}
	return ApplyDBSchema(ctx, db, provenance)
}

func InsertRows(ctx context.Context, db *sql.DB, table string, rows []SeedRow) error {
	if len(rows) == 0 {
		return nil
	}
	if err := validateIdentifier(table); err != nil {
		return err
	}
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		columns := make([]string, 0, len(row))
		for column := range row {
			if err := validateIdentifier(column); err != nil {
				return err
			}
			columns = append(columns, column)
		}
		sort.Strings(columns)
		placeholders := make([]string, len(columns))
		args := make([]any, len(columns))
		quotedColumns := make([]string, len(columns))
		for i, column := range columns {
			placeholders[i] = "?"
			quotedColumns[i] = quoteIdent(column)
			args[i] = row[column]
		}
		stmt := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", quoteIdent(table), strings.Join(quotedColumns, ", "), strings.Join(placeholders, ", "))
		if _, err := db.ExecContext(ctx, stmt, args...); err != nil {
			return fmt.Errorf("insert %s seed row: %w", table, err)
		}
	}
	return nil
}

func InspectTables(ctx context.Context, db *sql.DB) ([]TableInfo, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tables []TableInfo
	for rows.Next() {
		var table TableInfo
		if err := rows.Scan(&table.Name); err != nil {
			return nil, err
		}
		columns, err := inspectColumns(ctx, db, table.Name)
		if err != nil {
			return nil, err
		}
		table.Columns = columns
		tables = append(tables, table)
	}
	return tables, rows.Err()
}

func createTable(ctx context.Context, db *sql.DB, table TableSpec) error {
	if err := validateIdentifier(table.Name); err != nil {
		return err
	}
	if len(table.Columns) == 0 {
		return fmt.Errorf("table %s must define at least one column", table.Name)
	}
	columns := make([]string, 0, len(table.Columns))
	for _, column := range table.Columns {
		def, err := columnDefinition(column)
		if err != nil {
			return fmt.Errorf("table %s: %w", table.Name, err)
		}
		columns = append(columns, def)
	}
	stmt := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", quoteIdent(table.Name), strings.Join(columns, ", "))
	_, err := db.ExecContext(ctx, stmt)
	return err
}

func createIndex(ctx context.Context, db *sql.DB, tableName string, index IndexSpec) error {
	if err := validateIdentifier(tableName); err != nil {
		return err
	}
	if err := validateIdentifier(index.Name); err != nil {
		return err
	}
	if len(index.Columns) == 0 {
		return fmt.Errorf("index %s must define columns", index.Name)
	}
	columns := make([]string, len(index.Columns))
	for i, column := range index.Columns {
		if err := validateIdentifier(column); err != nil {
			return err
		}
		columns[i] = quoteIdent(column)
	}
	unique := ""
	if index.Unique {
		unique = "UNIQUE "
	}
	stmt := fmt.Sprintf("CREATE %sINDEX IF NOT EXISTS %s ON %s (%s)", unique, quoteIdent(index.Name), quoteIdent(tableName), strings.Join(columns, ", "))
	_, err := db.ExecContext(ctx, stmt)
	return err
}

func columnDefinition(column ColumnSpec) (string, error) {
	if err := validateIdentifier(column.Name); err != nil {
		return "", err
	}
	typ, err := normalizeSQLiteType(column.Type)
	if err != nil {
		return "", fmt.Errorf("column %s: %w", column.Name, err)
	}
	parts := []string{quoteIdent(column.Name), typ}
	if column.PrimaryKey {
		parts = append(parts, "PRIMARY KEY")
	}
	if column.Required && !column.PrimaryKey {
		parts = append(parts, "NOT NULL")
	}
	if column.References != "" {
		refParts := strings.Split(column.References, ".")
		if len(refParts) != 2 {
			return "", fmt.Errorf("column %s has invalid reference %q", column.Name, column.References)
		}
		if err := validateIdentifier(refParts[0]); err != nil {
			return "", err
		}
		if err := validateIdentifier(refParts[1]); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("REFERENCES %s(%s)", quoteIdent(refParts[0]), quoteIdent(refParts[1])))
	}
	return strings.Join(parts, " "), nil
}

func inspectColumns(ctx context.Context, db *sql.DB, table string) ([]string, error) {
	if err := validateIdentifier(table); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var defaultValue any
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			return nil, err
		}
		columns = append(columns, name)
	}
	return columns, rows.Err()
}

var identifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func validateIdentifier(identifier string) error {
	if !identifierRE.MatchString(identifier) {
		return fmt.Errorf("invalid sqlite identifier %q", identifier)
	}
	return nil
}

func quoteIdent(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func normalizeSQLiteType(typ string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(typ)) {
	case "TEXT", "INTEGER", "REAL", "BOOLEAN", "BLOB":
		return strings.ToUpper(strings.TrimSpace(typ)), nil
	default:
		return "", fmt.Errorf("unsupported sqlite column type %q", typ)
	}
}
