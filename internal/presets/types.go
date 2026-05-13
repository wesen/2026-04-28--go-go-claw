package presets

import (
	"errors"
	"fmt"
)

var (
	ErrPresetNotFound   = errors.New("preset not found")
	ErrInvalidParams    = errors.New("invalid preset parameters")
	ErrUnsafePath       = errors.New("unsafe generated path")
	ErrDuplicatePreset  = errors.New("duplicate preset id")
	ErrMaterializeExist = errors.New("materialized preset run already exists")
)

type ParameterType string

const (
	ParameterTypeString      ParameterType = "string"
	ParameterTypeTextarea    ParameterType = "textarea"
	ParameterTypeNumber      ParameterType = "number"
	ParameterTypeBoolean     ParameterType = "boolean"
	ParameterTypeSelect      ParameterType = "select"
	ParameterTypeMultiSelect ParameterType = "multiselect"
	ParameterTypeDate        ParameterType = "date"
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

type Preset struct {
	ID             string          `json:"id"`
	Version        string          `json:"version"`
	Title          string          `json:"title"`
	Summary        string          `json:"summary"`
	Category       string          `json:"category"`
	Difficulty     Difficulty      `json:"difficulty"`
	EstimatedRows  int             `json:"estimatedRows,omitempty"`
	Parameters     []ParameterSpec `json:"parameters"`
	InputSchema    DBSchema        `json:"inputSchema"`
	OutputSchema   DBSchema        `json:"outputSchema"`
	PromptTemplate string          `json:"promptTemplate,omitempty"`
	Tags           []string        `json:"tags,omitempty"`
}

type ParameterSpec struct {
	Name        string            `json:"name"`
	Label       string            `json:"label"`
	Type        ParameterType     `json:"type"`
	Required    bool              `json:"required,omitempty"`
	Default     any               `json:"default,omitempty"`
	Help        string            `json:"help,omitempty"`
	Placeholder string            `json:"placeholder,omitempty"`
	Options     []ParameterOption `json:"options,omitempty"`
	Min         *float64          `json:"min,omitempty"`
	Max         *float64          `json:"max,omitempty"`
	Pattern     string            `json:"pattern,omitempty"`
}

type ParameterOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Help  string `json:"help,omitempty"`
}

type DBSchema struct {
	Tables  []TableSpec `json:"tables"`
	Indexes []IndexSpec `json:"indexes,omitempty"`
	Views   []ViewSpec  `json:"views,omitempty"`
}

type TableSpec struct {
	Name          string           `json:"name"`
	Purpose       string           `json:"purpose,omitempty"`
	Columns       []ColumnSpec     `json:"columns"`
	SampleRows    []map[string]any `json:"sampleRows,omitempty"`
	EstimatedRows int              `json:"estimatedRows,omitempty"`
}

type ColumnSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	PrimaryKey  bool   `json:"primaryKey,omitempty"`
	References  string `json:"references,omitempty"`
	Description string `json:"description,omitempty"`
}

type IndexSpec struct {
	Name    string   `json:"name"`
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique,omitempty"`
}

type ViewSpec struct {
	Name        string `json:"name"`
	Purpose     string `json:"purpose,omitempty"`
	Description string `json:"description,omitempty"`
}

type TableSummary struct {
	Name string `json:"name"`
	Rows int    `json:"rows,omitempty"`
}

type SchemaSummary struct {
	Tables []TableSummary `json:"tables"`
}

type PreviewRequest struct {
	PresetID   string         `json:"presetId,omitempty"`
	Parameters map[string]any `json:"parameters"`
}

type PreviewResult struct {
	PresetID       string        `json:"presetId"`
	PresetVersion  string        `json:"presetVersion"`
	Valid          bool          `json:"valid"`
	Warnings       []string      `json:"warnings,omitempty"`
	FieldErrors    []FieldError  `json:"fieldErrors,omitempty"`
	RenderedPrompt string        `json:"renderedPrompt,omitempty"`
	InputSummary   SchemaSummary `json:"inputSummary"`
	OutputSummary  SchemaSummary `json:"outputSummary"`
}

type MaterializeRequest struct {
	RunID      string         `json:"runId,omitempty"`
	PresetID   string         `json:"presetId"`
	Parameters map[string]any `json:"parameters"`
	RunsDir    string         `json:"runsDir,omitempty"`
	Overwrite  bool           `json:"overwrite,omitempty"`
}

type MaterializeResult struct {
	RunID          string         `json:"runId"`
	PresetID       string         `json:"presetId"`
	PresetVersion  string         `json:"presetVersion"`
	InputDBPath    string         `json:"inputDbPath"`
	OutputDBPath   string         `json:"outputDbPath"`
	PresetJSONPath string         `json:"presetJsonPath,omitempty"`
	PromptPath     string         `json:"promptPath,omitempty"`
	Prompt         string         `json:"prompt"`
	Parameters     map[string]any `json:"parameters"`
}

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ParameterValidationError struct {
	PresetID string       `json:"presetId,omitempty"`
	Fields   []FieldError `json:"fields"`
}

func (e *ParameterValidationError) Error() string {
	if e == nil {
		return ErrInvalidParams.Error()
	}
	if e.PresetID == "" {
		return fmt.Sprintf("%s: %d field error(s)", ErrInvalidParams, len(e.Fields))
	}
	return fmt.Sprintf("%s for %q: %d field error(s)", ErrInvalidParams, e.PresetID, len(e.Fields))
}

func (e *ParameterValidationError) Unwrap() error { return ErrInvalidParams }

type PresetSummary struct {
	ID            string          `json:"id"`
	Version       string          `json:"version"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary"`
	Category      string          `json:"category"`
	Difficulty    Difficulty      `json:"difficulty"`
	EstimatedRows int             `json:"estimatedRows,omitempty"`
	Parameters    []ParameterSpec `json:"parameters"`
	OutputTables  []string        `json:"outputTables"`
	Tags          []string        `json:"tags,omitempty"`
}

type PresetListResponse struct {
	Presets []PresetSummary `json:"presets"`
}

type PresetDetailResponse struct {
	Preset Preset `json:"preset"`
}

type StartPresetRunRequest struct {
	RunID          string         `json:"run_id,omitempty"`
	Parameters     map[string]any `json:"parameters"`
	AgentImage     string         `json:"agent_image,omitempty"`
	PiMode         string         `json:"pi_mode,omitempty"`
	NoDocker       bool           `json:"no_docker,omitempty"`
	PiHomePath     string         `json:"pi_home_path,omitempty"`
	PiHomeReadOnly bool           `json:"pi_home_read_only,omitempty"`
}

type StartPresetRunResponse struct {
	SessionID string             `json:"sessionId"`
	RunID     string             `json:"runId"`
	Accepted  bool               `json:"accepted"`
	Status    string             `json:"status"`
	Preset    MaterializeSummary `json:"preset"`
}

type MaterializeSummary struct {
	ID             string `json:"id"`
	Version        string `json:"version"`
	InputDBPath    string `json:"inputDbPath"`
	OutputDBPath   string `json:"outputDbPath"`
	PresetJSONPath string `json:"presetJsonPath,omitempty"`
	PromptPath     string `json:"promptPath,omitempty"`
}

func (r MaterializeResult) ToSummary() MaterializeSummary {
	return MaterializeSummary{ID: r.PresetID, Version: r.PresetVersion, InputDBPath: r.InputDBPath, OutputDBPath: r.OutputDBPath, PresetJSONPath: r.PresetJSONPath, PromptPath: r.PromptPath}
}

func (p Preset) ToSummary() PresetSummary {
	return PresetSummary{
		ID:            p.ID,
		Version:       p.Version,
		Title:         p.Title,
		Summary:       p.Summary,
		Category:      p.Category,
		Difficulty:    p.Difficulty,
		EstimatedRows: p.EstimatedRows,
		Parameters:    append([]ParameterSpec(nil), p.Parameters...),
		OutputTables:  p.OutputSchema.TableNames(),
		Tags:          append([]string(nil), p.Tags...),
	}
}

func (s DBSchema) TableNames() []string {
	out := make([]string, 0, len(s.Tables))
	for _, table := range s.Tables {
		out = append(out, table.Name)
	}
	return out
}

func (s DBSchema) Summary() SchemaSummary {
	out := make([]TableSummary, 0, len(s.Tables))
	for _, table := range s.Tables {
		out = append(out, TableSummary{Name: table.Name, Rows: table.EstimatedRows})
	}
	return SchemaSummary{Tables: out}
}
