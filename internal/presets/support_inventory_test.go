package presets

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSupportTriageMaterializerSeedsRows(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()
	params, err := SupportTriagePreset().ValidateParameters(map[string]any{"task": "Triage urgent issues.", "priority_customers_only": true})
	require.NoError(t, err)
	require.NoError(t, MaterializeSupportTriageInput(ctx, db, params))
	assertCount(t, db, "customers", 3)
	assertCount(t, db, "tickets", 3)
	assertCount(t, db, "known_issues", 2)
	var outage int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM tickets WHERE subject LIKE '%503%'`).Scan(&outage))
	require.Equal(t, 2, outage)
}

func TestInventoryReorderMaterializerSeedsRows(t *testing.T) {
	ctx := context.Background()
	db := openMemoryDB(t)
	defer db.Close()
	params, err := InventoryReorderPreset().ValidateParameters(map[string]any{"task": "Plan east warehouse.", "warehouse": "east"})
	require.NoError(t, err)
	require.NoError(t, MaterializeInventoryReorderInput(ctx, db, params))
	assertCount(t, db, "products", 3)
	assertCount(t, db, "inventory", 2)
	assertCount(t, db, "sales_forecast", 4)
	var lowStock int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM inventory WHERE on_hand < reorder_point`).Scan(&lowStock))
	require.Equal(t, 2, lowStock)
}

func TestDefaultCatalogPresetsAllMaterialize(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	m := NewMaterializer(root, DefaultCatalog())
	m.Now = func() time.Time { return time.Date(2026, 5, 13, 16, 0, 0, 0, time.UTC) }
	for _, preset := range DefaultCatalog().List() {
		preset := preset
		t.Run(preset.ID, func(t *testing.T) {
			result, err := m.Materialize(ctx, MaterializeRequest{RunID: preset.ID + "-demo", PresetID: preset.ID, Parameters: map[string]any{"task": "Run demo for " + preset.ID}})
			require.NoError(t, err)
			require.FileExists(t, result.InputDBPath)
			require.FileExists(t, result.OutputDBPath)
			require.Equal(t, filepath.Join(root, "preset-runs", preset.ID+"-demo", "input.db"), result.InputDBPath)
		})
	}
}
