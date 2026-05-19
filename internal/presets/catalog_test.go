package presets

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultCatalogListsStableSortedPresets(t *testing.T) {
	catalog := DefaultCatalog()

	list := catalog.List()
	require.Len(t, list, 3)
	require.Equal(t, "inventory-reorder-v1", list[0].ID)
	require.Equal(t, "invoice-audit-v1", list[1].ID)
	require.Equal(t, "support-triage-v1", list[2].ID)

	summaries := catalog.Summaries()
	require.Len(t, summaries, 3)
	require.Equal(t, list[0].ID, summaries[0].ID)
	require.NotEmpty(t, summaries[1].OutputTables)
}

func TestCatalogGetMissingPreset(t *testing.T) {
	catalog := DefaultCatalog()

	_, err := catalog.Get("missing")
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrPresetNotFound))
	require.True(t, IsPresetNotFound(err))
}

func TestCatalogRejectsDuplicateIDs(t *testing.T) {
	preset := InvoiceAuditPreset()
	_, err := NewCatalog(preset, preset)
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrDuplicatePreset))
}

func TestInvoiceAuditDefaultsValidate(t *testing.T) {
	preset := InvoiceAuditPreset()

	normalized, err := preset.ValidateParameters(nil)
	require.NoError(t, err)
	require.Equal(t, "Find overdue invoices above $500 and draft next actions for account managers.", normalized["task"])
	require.Equal(t, int64(50000), normalized["minimum_amount_cents"])
	require.Equal(t, true, normalized["include_email_drafts"])
	require.Equal(t, "professional", normalized["tone"])
	require.Equal(t, "2026-05-13", normalized["today"])
}

func TestInvoiceAuditValidationRejectsInvalidParameters(t *testing.T) {
	preset := InvoiceAuditPreset()

	_, err := preset.ValidateParameters(map[string]any{
		"task":                 "",
		"minimum_amount_cents": -1,
		"tone":                 "sarcastic",
		"today":                "13-05-2026",
		"unknown":              true,
	})
	require.Error(t, err)

	var validationErr *ParameterValidationError
	require.ErrorAs(t, err, &validationErr)
	require.True(t, errors.Is(err, ErrInvalidParams))

	byField := map[string]string{}
	for _, field := range validationErr.Fields {
		byField[field.Field] = field.Code
	}
	require.Equal(t, "required", byField["task"])
	require.Equal(t, "min", byField["minimum_amount_cents"])
	require.Equal(t, "option", byField["tone"])
	require.Equal(t, "date", byField["today"])
	require.Equal(t, "unknown", byField["unknown"])
}

func TestSelectAndMultiselectValidation(t *testing.T) {
	preset := Preset{
		ID: "filters-v1",
		Parameters: []ParameterSpec{
			{Name: "single", Label: "Single", Type: ParameterTypeSelect, Required: true, Options: []ParameterOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}},
			{Name: "multi", Label: "Multi", Type: ParameterTypeMultiSelect, Options: []ParameterOption{{Value: "x", Label: "X"}, {Value: "y", Label: "Y"}}},
		},
	}

	normalized, err := preset.ValidateParameters(map[string]any{"single": "a", "multi": []any{"x", "y"}})
	require.NoError(t, err)
	require.Equal(t, "a", normalized["single"])
	require.Equal(t, []string{"x", "y"}, normalized["multi"])

	_, err = preset.ValidateParameters(map[string]any{"single": "c", "multi": []any{"z"}})
	require.Error(t, err)
}

func TestNumberParametersAcceptJSONFloatAndNumericString(t *testing.T) {
	preset := Preset{ID: "numbers-v1", Parameters: []ParameterSpec{{Name: "n", Label: "Number", Type: ParameterTypeNumber, Required: true}}}

	normalized, err := preset.ValidateParameters(map[string]any{"n": float64(42)})
	require.NoError(t, err)
	require.Equal(t, int64(42), normalized["n"])

	normalized, err = preset.ValidateParameters(map[string]any{"n": "42.5"})
	require.NoError(t, err)
	require.Equal(t, 42.5, normalized["n"])
}
