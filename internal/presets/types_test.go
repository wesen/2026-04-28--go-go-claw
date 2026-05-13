package presets

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPresetToSummaryHidesInternalFields(t *testing.T) {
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
		Parameters: []ParameterSpec{{
			Name:     "minimum_amount_cents",
			Label:    "Minimum amount",
			Type:     ParameterTypeNumber,
			Required: true,
			Default:  50000,
			Help:     "Ignore invoices below this amount.",
			Min:      &min,
			Max:      &max,
		}},
		InputSchema: DBSchema{Tables: []TableSpec{{Name: "customers"}}},
		OutputSchema: DBSchema{Tables: []TableSpec{
			{Name: "findings"},
			{Name: "recommended_actions"},
		}},
		PromptTemplate: "hidden from summary",
	}

	summary := preset.ToSummary()
	require.Equal(t, "invoice-audit-v1", summary.ID)
	require.Equal(t, "1.0.0", summary.Version)
	require.Equal(t, "Invoice Audit", summary.Title)
	require.Equal(t, "finance", summary.Category)
	require.Equal(t, DifficultyMedium, summary.Difficulty)
	require.Equal(t, 120, summary.EstimatedRows)
	require.Equal(t, []string{"findings", "recommended_actions"}, summary.OutputTables)
	require.Equal(t, []string{"finance", "collections"}, summary.Tags)
	require.Len(t, summary.Parameters, 1)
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
