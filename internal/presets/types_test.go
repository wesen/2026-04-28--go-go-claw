package presets

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPresetSummaryUsesFrontendFriendlyJSON(t *testing.T) {
	min := 10.0
	max := 100.0
	preset := Preset{
		ID:            "invoice-audit-v1",
		Version:       "1.0.0",
		Title:         "Invoice Audit",
		Summary:       "Find overdue invoices.",
		Category:      "finance",
		Difficulty:    DifficultyMedium,
		EstimatedRows: 120,
		Tags:          []string{"finance", "collections"},
		Parameters: []ParameterSpec{
			{
				Name:     "minimum_amount_cents",
				Label:    "Minimum amount",
				Type:     ParameterTypeNumber,
				Required: true,
				Default:  50000,
				Help:     "Ignore invoices below this amount.",
				Min:      &min,
				Max:      &max,
			},
		},
		OutputSchema: DBSchema{Tables: []TableSpec{
			{Name: "findings"},
			{Name: "recommended_actions"},
		}},
	}

	b, err := json.Marshal(preset.ToSummary())
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, "invoice-audit-v1", got["id"])
	require.Equal(t, "1.0.0", got["version"])
	require.Equal(t, "Invoice Audit", got["title"])
	require.Equal(t, "finance", got["category"])
	require.Equal(t, "medium", got["difficulty"])
	require.Equal(t, float64(120), got["estimatedRows"])
	require.NotContains(t, got, "inputSchema")
	require.NotContains(t, got, "promptTemplate")

	outputTables, ok := got["outputTables"].([]any)
	require.True(t, ok)
	require.Equal(t, []any{"findings", "recommended_actions"}, outputTables)
}

func TestPreviewResultJSONShape(t *testing.T) {
	preview := PreviewResult{
		PresetID:       "invoice-audit-v1",
		PresetVersion:  "1.0.0",
		Valid:          true,
		Warnings:       []string{"preview paths are estimates"},
		RenderedPrompt: "Inspect /data/input.db.",
		InputSummary:   SchemaSummary{Tables: []TableSummary{{Name: "customers", Rows: 25}}},
		OutputSummary:  SchemaSummary{Tables: []TableSummary{{Name: "findings"}}},
	}

	b, err := json.Marshal(preview)
	require.NoError(t, err)

	var got struct {
		PresetID       string        `json:"presetId"`
		PresetVersion  string        `json:"presetVersion"`
		Valid          bool          `json:"valid"`
		Warnings       []string      `json:"warnings"`
		RenderedPrompt string        `json:"renderedPrompt"`
		InputSummary   SchemaSummary `json:"inputSummary"`
		OutputSummary  SchemaSummary `json:"outputSummary"`
	}
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, preview.PresetID, got.PresetID)
	require.Equal(t, preview.PresetVersion, got.PresetVersion)
	require.Equal(t, preview.InputSummary.Tables[0].Name, got.InputSummary.Tables[0].Name)
	require.Equal(t, 25, got.InputSummary.Tables[0].Rows)
}

func TestMaterializeResultAndStartResponseJSONShape(t *testing.T) {
	result := MaterializeResult{
		RunID:          "run-1",
		PresetID:       "invoice-audit-v1",
		PresetVersion:  "1.0.0",
		InputDBPath:    ".claw-runs/preset-runs/run-1/input.db",
		OutputDBPath:   ".claw-runs/preset-runs/run-1/output.db",
		PresetJSONPath: ".claw-runs/preset-runs/run-1/preset.json",
		PromptPath:     ".claw-runs/preset-runs/run-1/prompt.md",
		Prompt:         "Inspect /data/input.db.",
		Parameters:     map[string]any{"task": "Find overdue invoices."},
	}

	resp := StartPresetRunResponse{
		SessionID: "run-1",
		RunID:     result.RunID,
		Accepted:  true,
		Status:    "starting",
		Preset: MaterializeSummary{
			ID:             result.PresetID,
			Version:        result.PresetVersion,
			InputDBPath:    result.InputDBPath,
			OutputDBPath:   result.OutputDBPath,
			PresetJSONPath: result.PresetJSONPath,
			PromptPath:     result.PromptPath,
		},
	}

	b, err := json.Marshal(resp)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, "run-1", got["sessionId"])
	require.Equal(t, "run-1", got["runId"])
	require.Equal(t, true, got["accepted"])
	preset, ok := got["preset"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "invoice-audit-v1", preset["id"])
	require.Equal(t, result.InputDBPath, preset["inputDbPath"])
	require.Equal(t, result.OutputDBPath, preset["outputDbPath"])
}

func TestParameterValidationErrorWrapsSentinel(t *testing.T) {
	err := &ParameterValidationError{
		PresetID: "invoice-audit-v1",
		Fields: []FieldError{{
			Field:   "task",
			Code:    "required",
			Message: "task is required",
		}},
	}

	require.ErrorContains(t, err, "invalid preset parameters")
	require.ErrorContains(t, err, "invoice-audit-v1")
	require.True(t, errors.Is(err, ErrInvalidParams))
}

func TestSchemaSummaryAndTableNames(t *testing.T) {
	schema := DBSchema{Tables: []TableSpec{
		{Name: "customers", EstimatedRows: 25},
		{Name: "invoices", EstimatedRows: 120},
	}}

	require.Equal(t, []string{"customers", "invoices"}, schema.TableNames())
	require.Equal(t, []TableSummary{{Name: "customers", Rows: 25}, {Name: "invoices", Rows: 120}}, schema.Summary().Tables)
}
