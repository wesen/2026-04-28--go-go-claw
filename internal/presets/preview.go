package presets

import (
	"bytes"
	"context"
	"fmt"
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
	return buf.String(), nil
}
