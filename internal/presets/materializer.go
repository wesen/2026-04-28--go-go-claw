package presets

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Materializer struct {
	Catalog *Catalog
	RunsDir string
	Now     func() time.Time
	NewID   func(Preset) string
}

func NewMaterializer(runsDir string, catalog *Catalog) *Materializer {
	if runsDir == "" {
		runsDir = ".claw-runs"
	}
	if catalog == nil {
		catalog = DefaultCatalog()
	}
	return &Materializer{Catalog: catalog, RunsDir: runsDir, Now: func() time.Time { return time.Now().UTC() }}
}

func (m *Materializer) Materialize(ctx context.Context, req MaterializeRequest) (MaterializeResult, error) {
	if m == nil {
		return MaterializeResult{}, fmt.Errorf("materializer is nil")
	}
	catalog := m.Catalog
	if catalog == nil {
		catalog = DefaultCatalog()
	}
	preset, err := catalog.Get(strings.TrimSpace(req.PresetID))
	if err != nil {
		return MaterializeResult{}, err
	}
	params, err := preset.ValidateParameters(req.Parameters)
	if err != nil {
		return MaterializeResult{}, err
	}
	prompt, err := RenderPrompt(preset, params)
	if err != nil {
		return MaterializeResult{}, err
	}
	runsDir := strings.TrimSpace(req.RunsDir)
	if runsDir == "" {
		runsDir = m.RunsDir
	}
	if runsDir == "" {
		runsDir = ".claw-runs"
	}
	runID := sanitizeRunID(strings.TrimSpace(req.RunID))
	if runID == "" {
		runID = m.newRunID(preset)
	}
	runDir := filepath.Join(runsDir, "preset-runs", runID)
	if err := EnsureUnderDir(runsDir, filepath.Join(runDir, "input.db")); err != nil {
		return MaterializeResult{}, err
	}
	if _, err := os.Stat(runDir); err == nil && !req.Overwrite {
		return MaterializeResult{}, fmt.Errorf("%w: preset run directory already exists: %s", ErrMaterializeExist, runDir)
	} else if err != nil && !os.IsNotExist(err) {
		return MaterializeResult{}, err
	}
	if req.Overwrite {
		if err := os.RemoveAll(runDir); err != nil {
			return MaterializeResult{}, err
		}
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return MaterializeResult{}, err
	}

	result := MaterializeResult{
		RunID:          runID,
		PresetID:       preset.ID,
		PresetVersion:  preset.Version,
		InputDBPath:    filepath.Join(runDir, "input.db"),
		OutputDBPath:   filepath.Join(runDir, "output.db"),
		PresetJSONPath: filepath.Join(runDir, "preset.json"),
		PromptPath:     filepath.Join(runDir, "prompt.md"),
		Prompt:         prompt,
		Parameters:     params,
	}

	inputDB, err := OpenGeneratedSQLite(ctx, runsDir, result.InputDBPath)
	if err != nil {
		return MaterializeResult{}, err
	}
	if err := ApplyProvenanceSchema(ctx, inputDB); err != nil {
		_ = inputDB.Close()
		return MaterializeResult{}, err
	}
	if err := m.materializeInput(ctx, inputDB, preset, params); err != nil {
		_ = inputDB.Close()
		return MaterializeResult{}, err
	}
	if err := inputDB.Close(); err != nil {
		return MaterializeResult{}, err
	}

	record := PresetRunRecord{RunID: runID, PresetID: preset.ID, PresetVersion: preset.Version, Parameters: params, InputDBPath: result.InputDBPath, OutputDBPath: result.OutputDBPath, Prompt: prompt, PresetJSONPath: result.PresetJSONPath, PromptPath: result.PromptPath}
	if err := InitPresetOutputDB(ctx, runsDir, result.OutputDBPath, preset, record); err != nil {
		return MaterializeResult{}, err
	}
	if err := writeJSONFile(result.PresetJSONPath, map[string]any{"preset": preset, "parameters": params, "materialization": result}); err != nil {
		return MaterializeResult{}, err
	}
	if err := os.WriteFile(result.PromptPath, []byte(prompt), 0o644); err != nil {
		return MaterializeResult{}, err
	}
	return result, nil
}

func (m *Materializer) materializeInput(ctx context.Context, db *sql.DB, preset Preset, params map[string]any) error {
	switch preset.ID {
	case "invoice-audit-v1":
		return MaterializeInvoiceAuditInput(ctx, db, params)
	case "support-triage-v1":
		return MaterializeSupportTriageInput(ctx, db, params)
	case "inventory-reorder-v1":
		return MaterializeInventoryReorderInput(ctx, db, params)
	default:
		return fmt.Errorf("preset %q does not have an input materializer", preset.ID)
	}
}

func (m *Materializer) newRunID(preset Preset) string {
	if m.NewID != nil {
		return sanitizeRunID(m.NewID(preset))
	}
	now := time.Now().UTC()
	if m.Now != nil {
		now = m.Now().UTC()
	}
	return sanitizeRunID(preset.ID + "-" + now.Format("20060102T150405.000000000"))
}

var unsafeRunIDChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

func sanitizeRunID(runID string) string {
	runID = strings.TrimSpace(runID)
	runID = unsafeRunIDChars.ReplaceAllString(runID, "-")
	runID = strings.Trim(runID, ".-")
	return runID
}

func writeJSONFile(path string, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return os.WriteFile(path, body, 0o644)
}
