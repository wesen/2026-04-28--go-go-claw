package presets

import (
	"testing"

	presetv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestPresetToProtoCoversDefaultsAndEnums(t *testing.T) {
	pb, err := PresetToProto(InvoiceAuditPreset())
	require.NoError(t, err)
	require.Equal(t, uint32(ProtoSchemaVersion), pb.SchemaVersion)
	require.Equal(t, "invoice-audit-v1", pb.Id)
	require.Equal(t, presetv1.Difficulty_DIFFICULTY_MEDIUM, pb.Difficulty)
	require.NotEmpty(t, pb.Parameters)
	require.NotEmpty(t, pb.InputSchema.Tables)
	require.NotEmpty(t, pb.OutputSchema.Tables)

	byName := map[string]*presetv1.ParameterSpec{}
	for _, spec := range pb.Parameters {
		byName[spec.Name] = spec
	}
	require.Equal(t, presetv1.ParameterType_PARAMETER_TYPE_TEXTAREA, byName["task"].Type)
	require.Equal(t, "Find overdue invoices above $500 and draft next actions for account managers.", byName["task"].DefaultValue.GetStringValue())
	require.Equal(t, presetv1.ParameterType_PARAMETER_TYPE_NUMBER, byName["minimum_amount_cents"].Type)
	require.Equal(t, float64(50000), byName["minimum_amount_cents"].DefaultValue.GetNumberValue())
	require.Equal(t, true, byName["include_email_drafts"].DefaultValue.GetBoolValue())
	require.Equal(t, "professional", byName["tone"].DefaultValue.GetStringValue())
}

func TestPreviewAndStartRequestFromProto(t *testing.T) {
	params, err := structpb.NewStruct(map[string]any{"task": "Audit.", "minimum_amount_cents": 75000, "include_email_drafts": true})
	require.NoError(t, err)

	preview := PreviewRequestFromProto(&presetv1.PreviewRequest{PresetId: "invoice-audit-v1", Parameters: params})
	require.Equal(t, "invoice-audit-v1", preview.PresetID)
	require.Equal(t, "Audit.", preview.Parameters["task"])
	require.Equal(t, float64(75000), preview.Parameters["minimum_amount_cents"])

	start := StartPresetRunRequestFromProto(&presetv1.StartPresetRunRequest{RunId: "run-1", Parameters: params, AgentImage: "agent", PiMode: "rpc", NoDocker: true, PiHomePath: "/tmp/pi", PiHomeReadOnly: true})
	require.Equal(t, "run-1", start.RunID)
	require.Equal(t, "agent", start.AgentImage)
	require.Equal(t, "rpc", start.PiMode)
	require.True(t, start.NoDocker)
	require.Equal(t, "/tmp/pi", start.PiHomePath)
	require.True(t, start.PiHomeReadOnly)
}

func TestResponseProtoJSONUsesLowerCamel(t *testing.T) {
	resp := StartPresetRunResponseToProto(StartPresetRunResponse{
		SessionID: "run-1",
		RunID:     "run-1",
		Accepted:  true,
		Status:    "starting",
		Preset: MaterializeSummary{
			ID:             "invoice-audit-v1",
			Version:        "1.0.0",
			InputDBPath:    "/runs/input.db",
			OutputDBPath:   "/runs/output.db",
			PresetJSONPath: "/runs/preset.json",
			PromptPath:     "/runs/prompt.md",
		},
	})
	body, err := protojson.MarshalOptions{UseProtoNames: false}.Marshal(resp)
	require.NoError(t, err)
	json := string(body)
	require.Contains(t, json, `"schemaVersion"`)
	require.Contains(t, json, `"sessionId"`)
	require.Contains(t, json, `"runId"`)
	require.Contains(t, json, `"inputDbPath"`)
	require.NotContains(t, json, `"session_id"`)
}

func TestPreviewResultToProtoFieldErrors(t *testing.T) {
	pb, err := PreviewResultToProto(PreviewResult{
		PresetID:      "invoice-audit-v1",
		PresetVersion: "1.0.0",
		Valid:         false,
		FieldErrors:   []FieldError{{Field: "task", Code: "required", Message: "Task is required"}},
		InputSummary:  SchemaSummary{Tables: []TableSummary{{Name: "customers", Rows: 5}}},
		OutputSummary: SchemaSummary{Tables: []TableSummary{{Name: "findings"}}},
	})
	require.NoError(t, err)
	require.Equal(t, uint32(ProtoSchemaVersion), pb.SchemaVersion)
	require.False(t, pb.Valid)
	require.Len(t, pb.FieldErrors, 1)
	require.Equal(t, "task", pb.FieldErrors[0].Field)
	require.Equal(t, int32(5), pb.InputSummary.Tables[0].Rows)
}
