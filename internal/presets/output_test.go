package presets

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitPresetOutputDBIncludesRunLogScenarioAndPresetRunTables(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	outputPath := filepath.Join(root, "preset-runs", "run-1", "output.db")
	preset := InvoiceAuditPreset()
	record := PresetRunRecord{
		RunID:         "run-1",
		PresetID:      preset.ID,
		PresetVersion: preset.Version,
		Parameters:    map[string]any{"task": "audit", "minimum_amount_cents": int64(50000)},
		InputDBPath:   filepath.Join(root, "preset-runs", "run-1", "input.db"),
		OutputDBPath:  outputPath,
		Prompt:        "audit prompt",
	}

	require.NoError(t, InitPresetOutputDB(ctx, root, outputPath, preset, record))

	db, err := OpenGeneratedSQLite(ctx, root, outputPath)
	require.NoError(t, err)
	defer db.Close()
	tables, err := InspectTables(ctx, db)
	require.NoError(t, err)

	byName := map[string]bool{}
	for _, table := range tables {
		byName[table.Name] = true
	}
	for _, table := range []string{"metadata", "runs", "events", "messages", "rpc_events", "preset_metadata", "preset_parameters", "preset_files", "preset_runs", "findings", "recommended_actions", "email_drafts", "agent_notes"} {
		require.True(t, byName[table], "missing table %s", table)
	}

	var presetID string
	var paramsJSON string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT preset_id, parameters_json FROM preset_runs WHERE run_id='run-1'`).Scan(&presetID, &paramsJSON))
	require.Equal(t, preset.ID, presetID)
	require.Contains(t, paramsJSON, "minimum_amount_cents")
}
