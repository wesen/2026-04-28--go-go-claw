package presets

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMaterializerCreatesFilesAndDatabases(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	m := NewMaterializer(root, DefaultCatalog())
	m.Now = func() time.Time { return time.Date(2026, 5, 13, 12, 34, 56, 0, time.UTC) }

	result, err := m.Materialize(ctx, MaterializeRequest{PresetID: "invoice-audit-v1", Parameters: map[string]any{"task": "Audit invoices above $750.", "minimum_amount_cents": 75000}})
	require.NoError(t, err)
	require.Equal(t, "invoice-audit-v1-20260513T123456.000000000", result.RunID)
	require.FileExists(t, result.InputDBPath)
	require.FileExists(t, result.OutputDBPath)
	require.FileExists(t, result.PresetJSONPath)
	require.FileExists(t, result.PromptPath)
	require.Contains(t, result.Prompt, "Audit invoices above $750.")

	promptBytes, err := os.ReadFile(result.PromptPath)
	require.NoError(t, err)
	require.Equal(t, result.Prompt, string(promptBytes))

	inputDB, err := OpenGeneratedSQLite(ctx, root, result.InputDBPath)
	require.NoError(t, err)
	defer inputDB.Close()
	assertCount(t, inputDB, "invoices", 6)

	outputDB, err := OpenGeneratedSQLite(ctx, root, result.OutputDBPath)
	require.NoError(t, err)
	defer outputDB.Close()
	var presetID string
	require.NoError(t, outputDB.QueryRowContext(ctx, `SELECT preset_id FROM preset_runs WHERE run_id=?`, result.RunID).Scan(&presetID))
	require.Equal(t, "invoice-audit-v1", presetID)
}

func TestMaterializerUsesInjectedRunIDAndRejectsOverwriteByDefault(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	m := NewMaterializer(root, DefaultCatalog())

	first, err := m.Materialize(ctx, MaterializeRequest{PresetID: "invoice-audit-v1", RunID: "demo/run 1", Parameters: map[string]any{"task": "Audit."}})
	require.NoError(t, err)
	require.Equal(t, "demo-run-1", first.RunID)

	_, err = m.Materialize(ctx, MaterializeRequest{PresetID: "invoice-audit-v1", RunID: "demo/run 1", Parameters: map[string]any{"task": "Audit."}})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrMaterializeExist))

	second, err := m.Materialize(ctx, MaterializeRequest{PresetID: "invoice-audit-v1", RunID: "demo/run 1", Overwrite: true, Parameters: map[string]any{"task": "Audit again."}})
	require.NoError(t, err)
	require.Equal(t, first.RunID, second.RunID)
	require.Contains(t, second.Prompt, "Audit again.")
}

func TestMaterializerRejectsUnsupportedMaterializer(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	catalog := MustCatalog(Preset{ID: "custom-v1", Version: "0.1.0", Parameters: []ParameterSpec{{Name: "task", Type: ParameterTypeTextarea, Required: true}}, InputSchema: DBSchema{Tables: []TableSpec{{Name: "items", Columns: []ColumnSpec{{Name: "id", Type: "TEXT"}}}}}, OutputSchema: DBSchema{Tables: []TableSpec{{Name: "results", Columns: []ColumnSpec{{Name: "id", Type: "TEXT"}}}}}, PromptTemplate: "Do {{ .Params.task }}"})
	m := NewMaterializer(root, catalog)

	_, err := m.Materialize(ctx, MaterializeRequest{PresetID: "custom-v1", RunID: "custom", Parameters: map[string]any{"task": "triage"}})
	require.Error(t, err)
	require.Contains(t, err.Error(), "does not have an input materializer")
	_, statErr := os.Stat(filepath.Join(root, "preset-runs", "custom", "output.db"))
	require.True(t, os.IsNotExist(statErr))
}
