package presets

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRenderPromptInvoiceAudit(t *testing.T) {
	preset := InvoiceAuditPreset()
	params, err := preset.ValidateParameters(map[string]any{
		"task":                 "Find overdue enterprise invoices.",
		"minimum_amount_cents": 75000,
		"include_email_drafts": true,
		"tone":                 "firm",
		"today":                "2026-05-13",
	})
	require.NoError(t, err)

	prompt, err := RenderPrompt(preset, params)
	require.NoError(t, err)
	require.Contains(t, prompt, "Find overdue enterprise invoices.")
	require.Contains(t, prompt, "minimum_amount_cents = 75000")
	require.Contains(t, prompt, "tone = firm")
	require.Contains(t, prompt, "/data/input.db")
	require.Contains(t, prompt, "/data/output.db")
	require.Contains(t, prompt, "Output database contract (mandatory):")
	require.Contains(t, prompt, "You may create and use additional scratch/work tables if helpful.")
	require.Contains(t, prompt, "You MUST write your final results into the required result tables")
	require.Contains(t, prompt, "Do NOT DROP, CREATE OR RECREATE, ALTER, RENAME, TRUNCATE")
	require.Contains(t, prompt, "findings — Prioritized invoice/customer findings.")
	require.Contains(t, prompt, "- run_id TEXT")
	require.Contains(t, prompt, "recommended_actions — Next actions for each finding.")
	require.Contains(t, prompt, "- finding_id TEXT (references findings.id)")
}

func TestCatalogPreviewIsSideEffectFreeAndStable(t *testing.T) {
	catalog := DefaultCatalog()

	preview, err := catalog.Preview(context.Background(), "invoice-audit-v1", PreviewRequest{Parameters: map[string]any{
		"task": "Find overdue invoices above $900.",
	}})
	require.NoError(t, err)
	require.True(t, preview.Valid)
	require.Equal(t, "invoice-audit-v1", preview.PresetID)
	require.Equal(t, "1.0.0", preview.PresetVersion)
	require.Contains(t, preview.RenderedPrompt, "Find overdue invoices above $900.")
	require.NotEmpty(t, preview.InputSummary.Tables)
	require.NotEmpty(t, preview.OutputSummary.Tables)
	require.Empty(t, preview.FieldErrors)

	// Preview should not create paths or mutate state. For now, the DTO only
	// contains prompt/schema summaries, so deterministic repeated calls should match.
	again, err := catalog.Preview(context.Background(), "invoice-audit-v1", PreviewRequest{Parameters: map[string]any{
		"task": "Find overdue invoices above $900.",
	}})
	require.NoError(t, err)
	require.Equal(t, preview, again)
}

func TestCatalogPreviewReturnsFieldErrors(t *testing.T) {
	catalog := DefaultCatalog()

	preview, err := catalog.Preview(context.Background(), "invoice-audit-v1", PreviewRequest{Parameters: map[string]any{
		"task": "",
		"tone": "unsupported",
	}})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidParams))
	require.False(t, preview.Valid)
	require.Equal(t, "invoice-audit-v1", preview.PresetID)
	require.NotEmpty(t, preview.FieldErrors)
	require.NotEmpty(t, preview.InputSummary.Tables)
	require.NotEmpty(t, preview.OutputSummary.Tables)
}

func TestCatalogPreviewMissingPreset(t *testing.T) {
	catalog := DefaultCatalog()
	_, err := catalog.Preview(context.Background(), "missing", PreviewRequest{})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrPresetNotFound))
}

func TestRenderPromptFailsForBrokenTemplate(t *testing.T) {
	preset := Preset{ID: "broken", PromptTemplate: "{{ .Params.missing }}"}
	_, err := RenderPrompt(preset, map[string]any{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "render prompt template")
}
