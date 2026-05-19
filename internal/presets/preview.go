package presets

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"text/template"
)

type PromptContext struct {
	Preset        Preset         `json:"preset"`
	Params        map[string]any `json:"params"`
	InputSummary  SchemaSummary  `json:"inputSummary"`
	OutputSummary SchemaSummary  `json:"outputSummary"`
}

func (c *Catalog) Preview(ctx context.Context, presetID string, req PreviewRequest) (PreviewResult, error) {
	_ = ctx
	preset, err := c.Get(presetID)
	if err != nil {
		return PreviewResult{}, err
	}
	params, err := preset.ValidateParameters(req.Parameters)
	if err != nil {
		result := PreviewResult{
			PresetID:      preset.ID,
			PresetVersion: preset.Version,
			Valid:         false,
			InputSummary:  preset.InputSchema.Summary(),
			OutputSummary: preset.OutputSchema.Summary(),
		}
		if validationErr, ok := err.(*ParameterValidationError); ok {
			result.FieldErrors = validationErr.Fields
		}
		return result, err
	}
	prompt, err := RenderPrompt(preset, params)
	if err != nil {
		return PreviewResult{}, err
	}
	return PreviewResult{
		PresetID:       preset.ID,
		PresetVersion:  preset.Version,
		Valid:          true,
		RenderedPrompt: prompt,
		InputSummary:   preset.InputSchema.Summary(),
		OutputSummary:  preset.OutputSchema.Summary(),
	}, nil
}

func RenderPrompt(preset Preset, params map[string]any) (string, error) {
	if preset.PromptTemplate == "" {
		return "", fmt.Errorf("preset %q has no prompt template", preset.ID)
	}
	ctx := PromptContext{
		Preset:        preset,
		Params:        params,
		InputSummary:  preset.InputSchema.Summary(),
		OutputSummary: preset.OutputSchema.Summary(),
	}
	tpl, err := template.New(preset.ID).Option("missingkey=error").Parse(preset.PromptTemplate)
	if err != nil {
		return "", fmt.Errorf("parse prompt template for %q: %w", preset.ID, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, ctx); err != nil {
		return "", fmt.Errorf("render prompt template for %q: %w", preset.ID, err)
	}
	return appendOutputSchemaContract(buf.String(), preset.OutputSchema), nil
}

func appendOutputSchemaContract(prompt string, schema DBSchema) string {
	contract := outputSchemaContract(schema)
	if contract == "" {
		return prompt
	}
	return strings.TrimRight(prompt, " \t\r\n") + "\n\n" + contract
}

func outputSchemaContract(schema DBSchema) string {
	if len(schema.Tables) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Output database contract (mandatory):\n")
	b.WriteString("- /data/output.db has already been initialized with the required result tables listed below.\n")
	b.WriteString("- You may create and use additional scratch/work tables if helpful.\n")
	b.WriteString("- You MUST write your final results into the required result tables using exactly the provided columns.\n")
	b.WriteString("- Do NOT DROP, CREATE OR RECREATE, ALTER, RENAME, TRUNCATE, or otherwise change the schema of the required result tables.\n")
	b.WriteString("- Do NOT delete rows from the required result tables except to correct rows you inserted during this run.\n")
	b.WriteString("- Before inserting final results, inspect the existing schema with `.schema` or `PRAGMA table_info(...)`, then use INSERT statements that name the target columns explicitly.\n")
	b.WriteString("- If you need extra intermediate structure, use separate scratch table names that are not any of the required result table names.\n")
	b.WriteString("\nRequired result table schemas:\n")
	for _, table := range schema.Tables {
		b.WriteString("\n")
		b.WriteString(table.Name)
		if table.Purpose != "" {
			b.WriteString(" — ")
			b.WriteString(table.Purpose)
		}
		b.WriteString("\n")
		b.WriteString("Columns:\n")
		for _, col := range table.Columns {
			b.WriteString("- ")
			b.WriteString(col.Name)
			b.WriteString(" ")
			b.WriteString(col.Type)
			attrs := []string{}
			if col.PrimaryKey {
				attrs = append(attrs, "primary key")
			}
			if col.Required {
				attrs = append(attrs, "required")
			}
			if col.References != "" {
				attrs = append(attrs, "references "+col.References)
			}
			if len(attrs) > 0 {
				b.WriteString(" (")
				b.WriteString(strings.Join(attrs, ", "))
				b.WriteString(")")
			}
			if col.Description != "" {
				b.WriteString(" — ")
				b.WriteString(col.Description)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
