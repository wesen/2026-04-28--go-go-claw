package presets

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-go-golems/claw-agent-runtime/internal/store"
)

type PresetRunRecord struct {
	RunID          string         `json:"runId"`
	PresetID       string         `json:"presetId"`
	PresetVersion  string         `json:"presetVersion"`
	Parameters     map[string]any `json:"parameters"`
	InputDBPath    string         `json:"inputDbPath"`
	OutputDBPath   string         `json:"outputDbPath"`
	Prompt         string         `json:"prompt"`
	PresetJSONPath string         `json:"presetJsonPath,omitempty"`
	PromptPath     string         `json:"promptPath,omitempty"`
}

func InitPresetOutputDB(ctx context.Context, runsDir, outputPath string, preset Preset, record PresetRunRecord) error {
	if err := EnsureUnderDir(runsDir, outputPath); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	st, err := store.Open(outputPath)
	if err != nil {
		return err
	}
	if err := st.Init(ctx); err != nil {
		_ = st.Close()
		return err
	}
	if err := st.Close(); err != nil {
		return err
	}

	db, err := OpenGeneratedSQLite(ctx, runsDir, outputPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := ApplyProvenanceSchema(ctx, db); err != nil {
		return err
	}
	if err := ApplyDBSchema(ctx, db, preset.OutputSchema); err != nil {
		return err
	}
	if err := ApplyPresetRunSchema(ctx, db); err != nil {
		return err
	}
	return InsertPresetRun(ctx, db, record)
}

func ApplyPresetRunSchema(ctx context.Context, db *sql.DB) error {
	schema := DBSchema{Tables: []TableSpec{{Name: "preset_runs", Columns: []ColumnSpec{
		{Name: "run_id", Type: "TEXT", PrimaryKey: true},
		{Name: "preset_id", Type: "TEXT", Required: true},
		{Name: "preset_version", Type: "TEXT", Required: true},
		{Name: "parameters_json", Type: "TEXT", Required: true},
		{Name: "input_db_path", Type: "TEXT", Required: true},
		{Name: "output_db_path", Type: "TEXT", Required: true},
		{Name: "prompt", Type: "TEXT", Required: true},
		{Name: "preset_json_path", Type: "TEXT"},
		{Name: "prompt_path", Type: "TEXT"},
	}}}}
	return ApplyDBSchema(ctx, db, schema)
}

func InsertPresetRun(ctx context.Context, db *sql.DB, record PresetRunRecord) error {
	if record.RunID == "" {
		return fmt.Errorf("run id is required")
	}
	parametersJSON, err := json.Marshal(record.Parameters)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO preset_runs(run_id,preset_id,preset_version,parameters_json,input_db_path,output_db_path,prompt,preset_json_path,prompt_path) VALUES(?,?,?,?,?,?,?,?,?)`,
		record.RunID, record.PresetID, record.PresetVersion, string(parametersJSON), record.InputDBPath, record.OutputDBPath, record.Prompt, record.PresetJSONPath, record.PromptPath)
	return err
}
