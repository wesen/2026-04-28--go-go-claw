package presets

import (
	"fmt"

	presetv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

const ProtoSchemaVersion uint32 = 1

func PresetToProto(p Preset) (*presetv1.Preset, error) {
	parameters, err := parameterSpecsToProto(p.Parameters)
	if err != nil {
		return nil, err
	}
	inputSchema, err := dbSchemaToProto(p.InputSchema)
	if err != nil {
		return nil, err
	}
	outputSchema, err := dbSchemaToProto(p.OutputSchema)
	if err != nil {
		return nil, err
	}
	return &presetv1.Preset{
		SchemaVersion:  ProtoSchemaVersion,
		Id:             p.ID,
		Version:        p.Version,
		Title:          p.Title,
		Summary:        p.Summary,
		Category:       p.Category,
		Difficulty:     difficultyToProto(p.Difficulty),
		Parameters:     parameters,
		InputSchema:    inputSchema,
		OutputSchema:   outputSchema,
		PromptTemplate: p.PromptTemplate,
		EstimatedRows:  int32(p.EstimatedRows),
		Tags:           append([]string(nil), p.Tags...),
	}, nil
}

func PresetSummaryToProto(s PresetSummary) (*presetv1.PresetSummary, error) {
	parameters, err := parameterSpecsToProto(s.Parameters)
	if err != nil {
		return nil, err
	}
	return &presetv1.PresetSummary{
		SchemaVersion: ProtoSchemaVersion,
		Id:            s.ID,
		Version:       s.Version,
		Title:         s.Title,
		Summary:       s.Summary,
		Category:      s.Category,
		Difficulty:    difficultyToProto(s.Difficulty),
		EstimatedRows: int32(s.EstimatedRows),
		Parameters:    parameters,
		OutputTables:  append([]string(nil), s.OutputTables...),
		Tags:          append([]string(nil), s.Tags...),
	}, nil
}

func PresetSummariesToProto(summaries []PresetSummary) (*presetv1.PresetListResponse, error) {
	out := &presetv1.PresetListResponse{SchemaVersion: ProtoSchemaVersion, Presets: make([]*presetv1.PresetSummary, 0, len(summaries))}
	for _, summary := range summaries {
		pb, err := PresetSummaryToProto(summary)
		if err != nil {
			return nil, err
		}
		out.Presets = append(out.Presets, pb)
	}
	return out, nil
}

func PresetDetailToProto(p Preset) (*presetv1.PresetDetailResponse, error) {
	preset, err := PresetToProto(p)
	if err != nil {
		return nil, err
	}
	return &presetv1.PresetDetailResponse{SchemaVersion: ProtoSchemaVersion, Preset: preset}, nil
}

func PreviewResultToProto(result PreviewResult) (*presetv1.PreviewResult, error) {
	return &presetv1.PreviewResult{
		SchemaVersion:  ProtoSchemaVersion,
		PresetId:       result.PresetID,
		PresetVersion:  result.PresetVersion,
		Valid:          result.Valid,
		Warnings:       append([]string(nil), result.Warnings...),
		FieldErrors:    fieldErrorsToProto(result.FieldErrors),
		RenderedPrompt: result.RenderedPrompt,
		InputSummary:   schemaSummaryToProto(result.InputSummary),
		OutputSummary:  schemaSummaryToProto(result.OutputSummary),
	}, nil
}

func StartPresetRunResponseToProto(sessionID, runID, status string, accepted bool, result MaterializeResult) *presetv1.StartPresetRunResponse {
	return &presetv1.StartPresetRunResponse{
		SchemaVersion: ProtoSchemaVersion,
		SessionId:     sessionID,
		RunId:         runID,
		Accepted:      accepted,
		Status:        status,
		Preset:        MaterializeResultToProtoSummary(result),
	}
}

func FieldErrorsToProto(errors []FieldError) []*presetv1.FieldError {
	return fieldErrorsToProto(errors)
}

func PreviewRequestFromProto(pb *presetv1.PreviewRequest) PreviewRequest {
	if pb == nil {
		return PreviewRequest{}
	}
	return PreviewRequest{PresetID: pb.GetPresetId(), Parameters: structToMap(pb.GetParameters())}
}

func StartPresetRunRequestFromProto(pb *presetv1.StartPresetRunRequest) StartPresetRunRequest {
	if pb == nil {
		return StartPresetRunRequest{}
	}
	return StartPresetRunRequest{
		RunID:          pb.GetRunId(),
		Parameters:     structToMap(pb.GetParameters()),
		AgentImage:     pb.GetAgentImage(),
		PiMode:         pb.GetPiMode(),
		NoDocker:       pb.GetNoDocker(),
		PiHomePath:     pb.GetPiHomePath(),
		PiHomeReadOnly: pb.GetPiHomeReadOnly(),
	}
}

func ParametersToProtoStruct(params map[string]any) (*structpb.Struct, error) {
	if params == nil {
		params = map[string]any{}
	}
	return structpb.NewStruct(params)
}

func fieldErrorsToProto(errors []FieldError) []*presetv1.FieldError {
	out := make([]*presetv1.FieldError, 0, len(errors))
	for _, err := range errors {
		out = append(out, &presetv1.FieldError{Field: err.Field, Code: err.Code, Message: err.Message})
	}
	return out
}

func MaterializeResultToProtoSummary(r MaterializeResult) *presetv1.MaterializeSummary {
	return &presetv1.MaterializeSummary{SchemaVersion: ProtoSchemaVersion, Id: r.PresetID, Version: r.PresetVersion, InputDbPath: r.InputDBPath, OutputDbPath: r.OutputDBPath, PresetJsonPath: r.PresetJSONPath, PromptPath: r.PromptPath}
}

func parameterSpecsToProto(specs []ParameterSpec) ([]*presetv1.ParameterSpec, error) {
	out := make([]*presetv1.ParameterSpec, 0, len(specs))
	for _, spec := range specs {
		defaultValue, err := valueToProto(spec.Default)
		if err != nil {
			return nil, fmt.Errorf("parameter %s default: %w", spec.Name, err)
		}
		out = append(out, &presetv1.ParameterSpec{
			Name:         spec.Name,
			Label:        spec.Label,
			Type:         parameterTypeToProto(spec.Type),
			Required:     spec.Required,
			DefaultValue: defaultValue,
			Help:         spec.Help,
			Placeholder:  spec.Placeholder,
			Options:      parameterOptionsToProto(spec.Options),
			Min:          spec.Min,
			Max:          spec.Max,
			Pattern:      spec.Pattern,
		})
	}
	return out, nil
}

func parameterOptionsToProto(options []ParameterOption) []*presetv1.ParameterOption {
	out := make([]*presetv1.ParameterOption, 0, len(options))
	for _, option := range options {
		out = append(out, &presetv1.ParameterOption{Value: option.Value, Label: option.Label, Help: option.Help})
	}
	return out
}

func dbSchemaToProto(schema DBSchema) (*presetv1.DbSchema, error) {
	tables := make([]*presetv1.TableSpec, 0, len(schema.Tables))
	for _, table := range schema.Tables {
		pb, err := tableSpecToProto(table)
		if err != nil {
			return nil, err
		}
		tables = append(tables, pb)
	}
	indexes := make([]*presetv1.IndexSpec, 0, len(schema.Indexes))
	for _, index := range schema.Indexes {
		indexes = append(indexes, &presetv1.IndexSpec{Name: index.Name, Table: index.Table, Columns: append([]string(nil), index.Columns...), Unique: index.Unique})
	}
	views := make([]*presetv1.ViewSpec, 0, len(schema.Views))
	for _, view := range schema.Views {
		views = append(views, &presetv1.ViewSpec{Name: view.Name, Purpose: view.Purpose, Description: view.Description})
	}
	return &presetv1.DbSchema{Tables: tables, Indexes: indexes, Views: views}, nil
}

func tableSpecToProto(table TableSpec) (*presetv1.TableSpec, error) {
	sampleRows := make([]*structpb.Struct, 0, len(table.SampleRows))
	for _, row := range table.SampleRows {
		pb, err := structpb.NewStruct(row)
		if err != nil {
			return nil, fmt.Errorf("table %s sample row: %w", table.Name, err)
		}
		sampleRows = append(sampleRows, pb)
	}
	columns := make([]*presetv1.ColumnSpec, 0, len(table.Columns))
	for _, column := range table.Columns {
		columns = append(columns, &presetv1.ColumnSpec{Name: column.Name, Type: column.Type, Required: column.Required, PrimaryKey: column.PrimaryKey, References: column.References, Description: column.Description})
	}
	return &presetv1.TableSpec{Name: table.Name, Purpose: table.Purpose, Columns: columns, SampleRows: sampleRows, EstimatedRows: int32(table.EstimatedRows)}, nil
}

func schemaSummaryToProto(summary SchemaSummary) *presetv1.SchemaSummary {
	out := make([]*presetv1.TableSummary, 0, len(summary.Tables))
	for _, table := range summary.Tables {
		out = append(out, &presetv1.TableSummary{Name: table.Name, Rows: int32(table.Rows)})
	}
	return &presetv1.SchemaSummary{Tables: out}
}

func valueToProto(value any) (*structpb.Value, error) {
	if value == nil {
		return nil, nil
	}
	return structpb.NewValue(value)
}

func structToMap(value *structpb.Struct) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value.AsMap()
}

func parameterTypeToProto(t ParameterType) presetv1.ParameterType {
	switch t {
	case ParameterTypeString:
		return presetv1.ParameterType_PARAMETER_TYPE_STRING
	case ParameterTypeTextarea:
		return presetv1.ParameterType_PARAMETER_TYPE_TEXTAREA
	case ParameterTypeNumber:
		return presetv1.ParameterType_PARAMETER_TYPE_NUMBER
	case ParameterTypeBoolean:
		return presetv1.ParameterType_PARAMETER_TYPE_BOOLEAN
	case ParameterTypeSelect:
		return presetv1.ParameterType_PARAMETER_TYPE_SELECT
	case ParameterTypeMultiSelect:
		return presetv1.ParameterType_PARAMETER_TYPE_MULTI_SELECT
	case ParameterTypeDate:
		return presetv1.ParameterType_PARAMETER_TYPE_DATE
	default:
		return presetv1.ParameterType_PARAMETER_TYPE_UNSPECIFIED
	}
}

func difficultyToProto(d Difficulty) presetv1.Difficulty {
	switch d {
	case DifficultyEasy:
		return presetv1.Difficulty_DIFFICULTY_EASY
	case DifficultyMedium:
		return presetv1.Difficulty_DIFFICULTY_MEDIUM
	case DifficultyHard:
		return presetv1.Difficulty_DIFFICULTY_HARD
	default:
		return presetv1.Difficulty_DIFFICULTY_UNSPECIFIED
	}
}
