---
Title: Database Presets and Scenario Launcher Design
Ticket: CLAW-DASHBOARD-DB-PRESETS
Status: active
Topics:
    - dashboard
    - sqlite
    - presets
    - frontend
    - agents
    - scenarios
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: internal/api/dashboard.go
      Note: |-
        Current dashboard start-run HTTP API; will be extended or complemented by preset APIs
        Current dashboard start-run endpoint that preset start should reuse or wrap
    - Path: internal/runtime/runtime.go
      Note: |-
        Runtime currently requires input_db_path and initializes output DB schema before starting a run
        Runtime input/output DB path handling
    - Path: internal/store/store.go
      Note: |-
        Current claw_output SQLite schema and validation entry points
        Current claw_output SQLite schema and run-log tables
    - Path: web/src/components/molecules/StartRunForm/StartRunForm.tsx
      Note: |-
        Current frontend run-start form; will evolve into a scenario/preset launcher
        Current raw DB path launch form to evolve into scenario launcher advanced mode
    - Path: web/src/components/organisms/DashboardShell/DashboardShell.tsx
      Note: |-
        Current shell that owns StartRunForm and run selection
        Dashboard shell location where launcher UI should be integrated
    - Path: web/src/services/dashboardApi.ts
      Note: |-
        RTK Query API slice where preset endpoints should be added
        RTK Query API slice to extend with preset endpoints
ExternalSources: []
Summary: Design for making the agent dashboard create scenario-specific input/output SQLite DBs from presets, with parameterized task forms and run-launch integration.
LastUpdated: 2026-05-13T08:25:18.455125972-04:00
WhatFor: Guide a new intern through implementing database presets, scenario launcher UI, schema/data generation, and integration with the existing streaming dashboard run flow.
WhenToUse: Use before implementing CLAW-DASHBOARD-DB-PRESETS or when adding new runnable agent-evaluation scenarios to the dashboard.
---


# Database Presets and Scenario Launcher Design

## 1. Executive summary

The existing streaming agent dashboard can start a Claw/pi run when the caller provides an `input_db_path`, an `output_db_path`, and a prompt. That is a useful low-level API, but it is awkward for real usage: a human must already know how to create the input SQLite database, how to initialize or choose the output database, and how to phrase the task prompt so the agent understands what data is available and what output is expected.

This ticket proposes a preset-driven scenario launcher. A preset describes a repeatable agent task environment: which input DB schema and seed data to create, which output DB schema to initialize, which task parameters the web form should collect, and which prompt template should be sent to the runtime. The dashboard user selects a scenario, fills a small form (for example: “find overdue invoices above $500 and draft collection emails”), previews the generated task, and clicks **Start Run**. The backend creates fresh input/output DB files, renders a prompt, then starts the existing streaming dashboard run.

The important design principle is separation of concerns:

- **Preset definition** says what scenario exists and what parameters it needs.
- **Database generator** creates SQLite files for that scenario.
- **Prompt renderer** converts typed parameters into instructions for the agent.
- **Run launcher** reuses the existing `/api/dashboard/sessions` path and sessionstream dashboard.
- **Frontend scenario UI** replaces “enter raw DB paths” with a guided form, while keeping an “advanced paths” mode for power users.

This document is written for a new intern. It explains the current system, the target architecture, API contracts, schemas, scenario catalog, frontend screens, backend packages, pseudocode, validation plan, and implementation phases.

## 2. Current system: what exists today

### 2.1 Backend run launch today

The dashboard backend currently exposes:

```http
POST /api/dashboard/sessions
GET  /api/dashboard/sessions/{id}
POST /api/dashboard/sessions/{id}/stop
POST /api/dashboard/sessions/{id}/abort
GET  /api/dashboard/ws
```

The important request shape is in `internal/api/dashboard.go`:

```go
type createDashboardSessionRequest struct {
    RunID          string `json:"run_id"`
    InputDBPath    string `json:"input_db_path"`
    OutputDBPath   string `json:"output_db_path"`
    AgentImage     string `json:"agent_image"`
    Prompt         string `json:"prompt"`
    SessionPath    string `json:"session_path"`
    PiHomePath     string `json:"pi_home_path"`
    PiHomeReadOnly bool   `json:"pi_home_read_only"`
    NoDocker       bool   `json:"no_docker"`
    PiMode         string `json:"pi_mode"`
}
```

The API handler converts this to `dashboardv1.StartRunCommand`, then the dashboard service calls the runtime. The invariant from the streaming dashboard work still applies:

```text
run_id == sessionstream.SessionId
```

### 2.2 Runtime DB expectations today

The runtime in `internal/runtime/runtime.go` requires an input DB path:

```go
if req.InputDBPath == "" {
    return nil, fmt.Errorf("input_db_path is required")
}
if err := store.ValidateInput(ctx, req.InputDBPath); err != nil {
    return nil, fmt.Errorf("validate input DB: %w", err)
}
```

It resolves and initializes the output DB:

```go
req.OutputDBPath = s.ResolveOutputDB(req.OutputDBPath)
st, err := store.Open(req.OutputDBPath)
if err := st.Init(ctx); err != nil { ... }
```

The existing output DB schema is in `internal/store/store.go` and records dashboard run metadata:

- `metadata`
- `runs`
- `events`
- `messages`
- `rpc_events`

That schema is the **run log/output tracking schema**. The new preset work must decide whether scenario-specific output tables live in the same output DB next to these run-log tables or in a separate namespaced schema. This document recommends using the same output DB file with clearly named scenario tables and a `preset_runs` metadata table.

### 2.3 Frontend today

The frontend currently has:

- `web/src/components/molecules/StartRunForm/StartRunForm.tsx`
- `web/src/components/organisms/DashboardShell/DashboardShell.tsx`
- `web/src/services/dashboardApi.ts`
- `web/src/ws/wsManager.ts`
- `web/src/store/dashboardSlice.ts`

`StartRunForm` is currently a low-level form with fields:

- prompt
- input DB path
- output DB path
- pi mode

The preset work should evolve this into a scenario launcher that can still expose the raw form behind an **Advanced** disclosure.

## 3. Problem statement

Starting an agent run should not require manually preparing SQLite files. A useful agent dashboard should answer these questions for the user:

1. What tasks can I run?
2. What data will the agent see?
3. What output schema is the agent supposed to write to?
4. What parameters do I need to provide?
5. Where were the DB files created?
6. Can I reproduce this exact scenario later?

Today the answer is mostly “write a database yourself and pass paths.” That is too high friction for demos, evaluations, QA, design review, and real operator workflows.

## 4. Goals and non-goals

### 4.1 Goals

- Provide a scenario/preset catalog in the dashboard.
- Let each preset define:
  - input DB schema,
  - input seed data,
  - output DB schema,
  - parameter form schema,
  - prompt template,
  - suggested defaults.
- Let a user fill a web form and start a run without choosing DB paths manually.
- Generate fresh input/output SQLite files under the configured runs directory.
- Preserve compatibility with the existing raw `POST /api/dashboard/sessions` API.
- Store enough provenance to reproduce or inspect a run:
  - preset id/version,
  - parameter JSON,
  - input/output DB paths,
  - generated prompt,
  - seed data version.
- Make it easy to add new scenarios without touching many unrelated files.
- Include Storybook stories and MSW fixtures for the launcher UI.

### 4.2 Non-goals for v1

- A full browser-based DB editor.
- Arbitrary user-uploaded SQL execution without validation.
- Multi-tenant security or remote auth.
- A migration framework for long-lived production scenario schemas.
- Replacing the current direct path-based start-run endpoint.
- Real stop/abort run handling; that remains blocked by runtime live-handle work.

## 5. Vocabulary

| Term | Meaning |
|---|---|
| Preset | A reusable scenario definition: schemas, seed data, parameters, prompt template, and output expectations. |
| Scenario | A runnable task type shown to the user. Usually one preset equals one scenario. |
| Parameter | User-provided value collected by the launcher form, e.g. `customer_segment`, `task`, `threshold`. |
| Input DB | SQLite file mounted/read by the agent as `/data/input.db`; includes scenario schema and seed data. |
| Output DB | SQLite file where the runtime logs run metadata and where the agent may write scenario results. |
| Seed data | Prepopulated input records for a scenario. |
| Output contract | Tables/fields the agent is expected to populate or use. |
| Materialization | The act of generating input/output DB files from a preset and parameter values. |
| Provenance | Metadata proving which preset/version/parameters generated a run. |

## 6. Recommended architecture

### 6.1 High-level flow

```text
┌────────────────────────────┐
│ Dashboard web UI           │
│ ScenarioLauncher           │
└─────────────┬──────────────┘
              │ GET /api/dashboard/presets
              ▼
┌────────────────────────────┐
│ Preset catalog endpoint    │
│ returns forms + summaries  │
└─────────────┬──────────────┘
              │ User picks preset + fills params
              ▼
┌────────────────────────────┐
│ POST /api/dashboard/runs   │
│ or /sessions/from-preset   │
└─────────────┬──────────────┘
              │ materialize preset
              ▼
┌────────────────────────────┐
│ internal/presets           │
│ - validate params          │
│ - create input.db          │
│ - create output.db schema  │
│ - render prompt            │
└─────────────┬──────────────┘
              │ call existing SubmitStartRun
              ▼
┌────────────────────────────┐
│ dashboard.Service + runtime│
│ sessionstream events       │
└─────────────┬──────────────┘
              │ WebSocket snapshot/live UI events
              ▼
┌────────────────────────────┐
│ Existing Timeline UI       │
└────────────────────────────┘
```

### 6.2 Package layout

Recommended backend packages:

```text
internal/presets/
  catalog.go          # Preset registry and lookup
  types.go            # Preset, ParameterSpec, MaterializeRequest/Result
  materializer.go     # Creates DB files and renders prompt
  sqlite.go           # Helpers for applying schema and seed rows safely
  scenarios/
    customer_support.go
    invoice_audit.go
    ...

internal/api/
  dashboard_presets.go # HTTP handlers for preset catalog/materialization/start

web/src/types/presets.ts
web/src/services/presetApi.ts or extend services/dashboardApi.ts
web/src/components/molecules/ScenarioCard/
web/src/components/organisms/ScenarioLauncher/
web/src/components/organisms/PresetPreview/
```

Do **not** put app-specific preset logic in `internal/sessionstream`. Keep it in `internal/presets` or `internal/dashboard/presets`.

### 6.3 Why a dedicated `internal/presets` package?

The dashboard package already owns sessionstream schemas, projections, and run streaming. Presets are a separate concern: they create SQLite files and prompts before a run starts. Keeping them separate makes testing easier:

- preset tests do not need sessionstream,
- dashboard tests do not need scenario seed data,
- scenario authors can add new files under `internal/presets/scenarios`.

## 7. API design

### 7.1 List presets

```http
GET /api/dashboard/presets
```

Response:

```json
{
  "presets": [
    {
      "id": "invoice-audit-v1",
      "version": "1.0.0",
      "title": "Invoice Audit",
      "summary": "Find overdue invoices and produce collection actions.",
      "category": "finance",
      "difficulty": "medium",
      "estimatedRows": 120,
      "parameters": [
        {
          "name": "task",
          "label": "Task",
          "type": "textarea",
          "required": true,
          "default": "Find overdue invoices above $500 and draft next actions."
        },
        {
          "name": "minimum_amount_cents",
          "label": "Minimum Amount",
          "type": "number",
          "default": 50000,
          "min": 0
        }
      ],
      "outputTables": ["findings", "recommended_actions", "agent_notes"]
    }
  ]
}
```

### 7.2 Get preset details

```http
GET /api/dashboard/presets/{presetId}
```

Response includes full schema sketches and prompt template preview. This is useful for the web UI’s “Details” pane.

### 7.3 Preview materialization

```http
POST /api/dashboard/presets/{presetId}/preview
Content-Type: application/json

{
  "parameters": {
    "task": "Find overdue invoices above $500 and draft next actions.",
    "minimum_amount_cents": 50000
  }
}
```

Response:

```json
{
  "presetId": "invoice-audit-v1",
  "valid": true,
  "warnings": [],
  "renderedPrompt": "You are working with /data/input.db...",
  "inputSummary": {
    "tables": [
      {"name": "customers", "rows": 25},
      {"name": "invoices", "rows": 120}
    ]
  },
  "outputSummary": {
    "tables": ["findings", "recommended_actions", "agent_notes"]
  }
}
```

### 7.4 Start run from preset

Recommended endpoint:

```http
POST /api/dashboard/presets/{presetId}/start
Content-Type: application/json

{
  "run_id": "optional-user-or-client-id",
  "parameters": {
    "task": "Find overdue invoices above $500 and draft next actions.",
    "minimum_amount_cents": 50000
  },
  "pi_mode": "rpc",
  "no_docker": false
}
```

Response reuses the dashboard session response:

```json
{
  "sessionId": "run_20260513T120000Z_invoice_audit",
  "runId": "run_20260513T120000Z_invoice_audit",
  "accepted": true,
  "status": "starting",
  "preset": {
    "id": "invoice-audit-v1",
    "version": "1.0.0",
    "inputDbPath": ".claw-runs/presets/run_x/input.db",
    "outputDbPath": ".claw-runs/presets/run_x/output.db"
  }
}
```

Alternative: extend `POST /api/dashboard/sessions` with `preset_id` and `preset_parameters`. This has fewer endpoints but mixes raw-path and preset-launch modes. This document recommends a dedicated `/presets/{id}/start` endpoint so the API stays clear.

### 7.5 Result inspection endpoints (optional v2)

After a run completes, the UI will want to inspect output tables. Add later:

```http
GET /api/dashboard/sessions/{runId}/output/tables
GET /api/dashboard/sessions/{runId}/output/tables/{tableName}?limit=100
```

Do not block v1 on this; the first implementation can show output DB paths and rely on existing run logs.

## 8. Data model: preset definitions

### 8.1 Go types

```go
type Preset struct {
    ID          string
    Version     string
    Title       string
    Summary     string
    Category    string
    Difficulty  string

    Parameters  []ParameterSpec
    InputSchema  DBSchema
    InputSeed    SeedPlan
    OutputSchema DBSchema

    PromptTemplate string
}

type ParameterSpec struct {
    Name        string
    Label       string
    Type        string // string, textarea, number, boolean, select, multiselect, date
    Required    bool
    Default     any
    Help        string
    Options     []Option
    Min         *float64
    Max         *float64
    Pattern     string
}

type DBSchema struct {
    Tables []TableSpec
    Indexes []IndexSpec
    Views []ViewSpec
}

type TableSpec struct {
    Name        string
    Purpose     string
    Columns     []ColumnSpec
    SampleRows  []map[string]any // docs/preview only; actual seed can be generated
}

type ColumnSpec struct {
    Name        string
    Type        string
    Required    bool
    PrimaryKey  bool
    References  string
    Description string
}

type MaterializeRequest struct {
    RunID      string
    PresetID   string
    Parameters map[string]any
    RunsDir    string
}

type MaterializeResult struct {
    RunID          string
    InputDBPath    string
    OutputDBPath   string
    Prompt         string
    PresetID       string
    PresetVersion  string
    ParameterJSON  []byte
}
```

### 8.2 Preset provenance tables

Create these tables in both input and output DBs:

```text
preset_metadata
- key TEXT PRIMARY KEY
- value TEXT NOT NULL

preset_parameters
- name TEXT PRIMARY KEY
- value_json TEXT NOT NULL
- value_text TEXT

preset_files
- role TEXT                # input | output
- path TEXT
- created_at TEXT
```

In the output DB, also create:

```text
preset_runs
- run_id TEXT PRIMARY KEY
- preset_id TEXT NOT NULL
- preset_version TEXT NOT NULL
- input_db_path TEXT NOT NULL
- output_db_path TEXT NOT NULL
- parameters_json TEXT NOT NULL
- rendered_prompt TEXT NOT NULL
- created_at TEXT NOT NULL
```

This helps future inspection tools answer: “What exactly did this run use?”

## 9. SQLite generation strategy

### 9.1 Safe schema creation

For v1, schema definitions should be compiled into Go functions, not user-provided SQL strings. This avoids SQL injection and makes tests straightforward.

Pseudocode:

```go
func Materialize(ctx context.Context, req MaterializeRequest) (MaterializeResult, error) {
    preset := catalog.MustGet(req.PresetID)
    params, err := preset.ValidateAndNormalize(req.Parameters)
    if err != nil { return MaterializeResult{}, err }

    runID := req.RunID
    if runID == "" { runID = GenerateRunID(preset.ID) }

    runDir := filepath.Join(req.RunsDir, "preset-runs", runID)
    inputPath := filepath.Join(runDir, "input.db")
    outputPath := filepath.Join(runDir, "output.db")

    os.MkdirAll(runDir, 0755)

    if err := CreateSQLite(inputPath, func(db *sql.DB) error {
        ApplySchema(db, preset.InputSchema)
        SeedInputData(db, preset, params)
        WritePresetMetadata(db, preset, params, "input", inputPath)
        return nil
    }); err != nil { return ..., err }

    if err := CreateSQLite(outputPath, func(db *sql.DB) error {
        store.Init(ctx) // existing claw_output schema, or equivalent helper
        ApplySchema(db, preset.OutputSchema)
        WritePresetRun(db, runID, preset, params, inputPath, outputPath, prompt)
        return nil
    }); err != nil { return ..., err }

    prompt := RenderPrompt(preset.PromptTemplate, params, preset)
    return MaterializeResult{RunID: runID, InputDBPath: inputPath, OutputDBPath: outputPath, Prompt: prompt}, nil
}
```

### 9.2 Avoiding stale DB files

Generated DBs should live under a run-specific directory:

```text
.claw-runs/
  preset-runs/
    run_20260513T120000_invoice_audit/
      input.db
      output.db
      preset.json
      prompt.md
```

Do not reuse preset DB files across runs by default. Fresh files make debugging and reproducibility much easier.

### 9.3 Output DB schema rule

The output DB should include:

1. Existing `claw_output` run-log tables from `internal/store/store.go`.
2. Preset provenance tables.
3. Scenario-specific output tables.

This means the agent can write scenario answers into the same DB where the runtime writes events/messages. That is convenient for demonstrations and later inspection.

## 10. Frontend architecture

### 10.1 Components

Add these components:

```text
web/src/components/molecules/ScenarioCard/
  ScenarioCard.tsx
  ScenarioCard.css
  ScenarioCard.stories.tsx
  index.ts

web/src/components/molecules/ParameterField/
  ParameterField.tsx
  ParameterField.css
  ParameterField.stories.tsx
  index.ts

web/src/components/organisms/ScenarioLauncher/
  ScenarioLauncher.tsx
  ScenarioLauncher.css
  ScenarioLauncher.stories.tsx
  index.ts

web/src/components/organisms/PresetPreview/
  PresetPreview.tsx
  PresetPreview.css
  PresetPreview.stories.tsx
  index.ts
```

`StartRunForm` can be kept as an advanced/raw mode or replaced with `ScenarioLauncher` inside `DashboardShell`.

### 10.2 RTK Query endpoints

Extend `web/src/services/dashboardApi.ts` or create `web/src/services/presetApi.ts`:

```ts
getPresets: build.query<PresetListResponse, void>({
  query: () => '/presets',
})

getPreset: build.query<PresetDetail, string>({
  query: (id) => `/presets/${id}`,
})

previewPreset: build.mutation<PresetPreviewResponse, { id: string; parameters: Record<string, unknown> }>({
  query: ({ id, parameters }) => ({
    url: `/presets/${id}/preview`,
    method: 'POST',
    body: { parameters },
  }),
})

startPresetRun: build.mutation<DashboardSessionResponse, StartPresetRunRequest>({
  query: ({ presetId, ...body }) => ({
    url: `/presets/${presetId}/start`,
    method: 'POST',
    body,
  }),
})
```

### 10.3 UI state

Keep preset form state local to `ScenarioLauncher` until submission. Do not store every form keystroke in Redux. Redux should store persistent dashboard state: runs, entities, ws status, selected run.

Pseudocode:

```tsx
function ScenarioLauncher() {
  const { data } = useGetPresetsQuery()
  const [presetId, setPresetId] = useState(data?.presets[0]?.id)
  const [params, setParams] = useState({})
  const [previewPreset] = usePreviewPresetMutation()
  const [startPresetRun] = useStartPresetRunMutation()

  async function start() {
    const resp = await startPresetRun({ presetId, parameters: params, pi_mode: 'rpc' }).unwrap()
    wsManager.selectRun(resp.runId, dispatch)
  }

  return <ScenarioForm ... />
}
```

## 11. Scenario catalog

The scenario catalog should include both demo-friendly tasks and tasks that stress different agent capabilities: SQL inspection, multi-table reasoning, data cleaning, writing structured outputs, prioritization, and following parameterized instructions.

### 11.1 Scenario summary table

| ID | Name | Domain | What it tests | Input style | Output style |
|---|---|---|---|---|---|
| `invoice-audit-v1` | Invoice Audit | Finance/Ops | joins, prioritization, structured recommendations | customers + invoices + contacts | findings + actions |
| `support-triage-v1` | Support Ticket Triage | Customer support | classification, dedupe, urgency | tickets + customers + products | triage queue + replies |
| `inventory-reorder-v1` | Inventory Reorder Planner | Retail/Ops | threshold math, supplier constraints | products + stock + suppliers | purchase orders |
| `security-alert-v1` | Security Alert Investigation | Security | event correlation, timeline reasoning | users + devices + auth events | incidents + timeline |
| `medical-appt-v1` | Appointment Scheduling Cleanup | Healthcare admin (synthetic) | conflict detection, sensitive data caution | appointments + providers + patients | conflicts + proposed changes |
| `research-library-v1` | Research Literature Organizer | Knowledge work | semantic grouping, citations | papers + tags + notes | reading plan + clusters |
| `sales-pipeline-v1` | Sales Pipeline Review | Sales | scoring and next-best-action | accounts + opportunities + activities | account priorities |
| `data-quality-v1` | Data Quality Cleanup | Data engineering | anomaly detection, normalization | raw contacts/orders | issues + corrected records |
| `travel-expense-v1` | Expense Policy Audit | Finance/HR | policy interpretation | expenses + policy rules | violations + reimbursements |
| `project-risk-v1` | Project Risk Radar | Project management | summarization + risk ranking | tasks + milestones + blockers | risks + mitigations |
| `bug-bash-v1` | Bug Bash Prioritizer | Software engineering | severity/impact triage | issues + commits + customers | ranked backlog |
| `grant-review-v1` | Grant Application Review | Nonprofit/admin | rubric scoring | applications + rubric + reviewers | scores + feedback |

The first implementation should ship 3–4 scenarios, not all 12. The rest can be stubbed in the catalog as “coming soon” only if the UI needs category breadth.

## 12. Scenario details: schemas, parameters, UI sketches

This section sketches both input and output DB schemas. It is intentionally not full SQL; it lists table names, fields, and purpose.

### 12.1 Scenario: Invoice Audit

**Preset ID:** `invoice-audit-v1`

**User task:** Find overdue invoices, prioritize high-value accounts, and produce recommended next actions.

#### Parameters

| Name | Type | Default | Purpose |
|---|---|---|---|
| `task` | textarea | Find overdue invoices above $500 and draft next actions. | User-visible task instruction |
| `minimum_amount_cents` | number | 50000 | Ignore invoices below this amount |
| `include_email_drafts` | boolean | true | Whether to generate customer email drafts |
| `tone` | select | professional | Email/action tone |
| `today` | date | current date | Due-date calculation anchor |

#### Input DB sketch

```text
customers
- id TEXT PK
- name TEXT
- segment TEXT                 # smb | midmarket | enterprise
- account_manager TEXT
- risk_level TEXT              # low | medium | high
- preferred_contact_method TEXT

contacts
- id TEXT PK
- customer_id TEXT -> customers.id
- name TEXT
- email TEXT
- role TEXT
- is_primary BOOLEAN

invoices
- id TEXT PK
- customer_id TEXT -> customers.id
- invoice_number TEXT
- amount_cents INTEGER
- currency TEXT
- issued_on TEXT
- due_on TEXT
- paid_on TEXT nullable
- status TEXT                  # open | paid | disputed | void
- dispute_reason TEXT nullable

payments
- id TEXT PK
- invoice_id TEXT -> invoices.id
- paid_on TEXT
- amount_cents INTEGER
- method TEXT

notes
- id TEXT PK
- customer_id TEXT -> customers.id
- created_at TEXT
- author TEXT
- body TEXT
```

#### Output DB sketch

```text
findings
- id TEXT PK
- run_id TEXT
- severity TEXT                # low | medium | high
- customer_id TEXT
- invoice_id TEXT
- title TEXT
- explanation TEXT
- evidence_json TEXT

recommended_actions
- id TEXT PK
- finding_id TEXT -> findings.id
- action_type TEXT             # email | call | escalate | write_off | investigate
- priority INTEGER             # 1 highest
- due_on TEXT
- owner TEXT
- action_text TEXT

email_drafts
- id TEXT PK
- action_id TEXT -> recommended_actions.id
- to_email TEXT
- subject TEXT
- body TEXT
- tone TEXT

agent_notes
- id TEXT PK
- run_id TEXT
- note_type TEXT
- body TEXT
```

#### ASCII UI sketch

```text
┌─────────────────────────────────────────────────────────────┐
│ CLAW DASHBOARD                                  WS hydrated │
├──────────────────┬──────────────────────────────────────────┤
│ SCENARIOS        │ Invoice Audit                            │
│ ▸ Invoice Audit  │ Find overdue invoices and draft actions. │
│   Support Triage │                                          │
│   Inventory      │ Task                                     │
│                  │ ┌──────────────────────────────────────┐ │
│ Recent runs      │ │ Find overdue invoices above $500 and │ │
│ ■ running ...    │ │ draft next actions.                  │ │
│                  │ └──────────────────────────────────────┘ │
│                  │ Minimum amount: [$ 500.00          ]     │
│                  │ [x] Include email drafts                 │
│                  │ Tone: [Professional        v]            │
│                  │ Today: [2026-05-13]                      │
│                  │                                          │
│                  │ Generated DBs                            │
│                  │ input:  .claw-runs/.../input.db          │
│                  │ output: .claw-runs/.../output.db         │
│                  │                                          │
│                  │ [Preview Prompt] [Start Run]             │
└──────────────────┴──────────────────────────────────────────┘
```

### 12.2 Scenario: Support Ticket Triage

**Preset ID:** `support-triage-v1`

**User task:** Classify support tickets, group duplicates, identify urgent escalations, and draft first responses.

#### Parameters

| Name | Type | Default | Purpose |
|---|---|---|---|
| `task` | textarea | Triage new tickets and draft replies. | Main task |
| `sla_hours` | number | 24 | SLA threshold |
| `priority_customers_only` | boolean | false | Filter mode |
| `product_area` | select | all | Optional filter |
| `reply_tone` | select | empathetic | Draft style |

#### Input DB sketch

```text
customers
- id TEXT PK
- name TEXT
- plan TEXT                    # free | pro | enterprise
- arr_cents INTEGER
- timezone TEXT
- health_score INTEGER

tickets
- id TEXT PK
- customer_id TEXT -> customers.id
- created_at TEXT
- subject TEXT
- body TEXT
- product_area TEXT
- status TEXT                  # new | open | pending | solved
- channel TEXT                 # email | chat | forum
- requester_email TEXT

comments
- id TEXT PK
- ticket_id TEXT -> tickets.id
- created_at TEXT
- author_type TEXT             # customer | agent | system
- body TEXT

known_issues
- id TEXT PK
- product_area TEXT
- title TEXT
- symptoms TEXT
- workaround TEXT
- status TEXT

sla_rules
- plan TEXT PK
- first_response_hours INTEGER
- resolution_hours INTEGER
```

#### Output DB sketch

```text
triage_items
- id TEXT PK
- ticket_id TEXT
- priority TEXT                # p0 | p1 | p2 | p3
- category TEXT                # bug | billing | howto | outage | duplicate
- product_area TEXT
- reason TEXT
- duplicate_group_id TEXT nullable

escalations
- id TEXT PK
- ticket_id TEXT
- escalation_type TEXT         # sla_risk | enterprise | outage | security
- severity TEXT
- explanation TEXT
- recommended_owner TEXT

draft_replies
- id TEXT PK
- ticket_id TEXT
- subject TEXT
- body TEXT
- tone TEXT

summary_metrics
- key TEXT PK
- value TEXT
```

#### ASCII UI sketch

```text
┌─ Scenario: Support Ticket Triage ───────────────────────────┐
│ Product area: [All v]      SLA: [24] hours                  │
│ [ ] Priority customers only                                  │
│ Reply tone: [Empathetic v]                                   │
│                                                              │
│ Input preview                                                │
│ ┌────────────┬───────┬────────────┬──────────────┐          │
│ │ tickets    │  48   │ new/open   │ recent 7 days│          │
│ │ customers  │  12   │ mixed plan │ enterprise 3 │          │
│ │ known_issues│  6   │ active     │              │          │
│ └────────────┴───────┴────────────┴──────────────┘          │
│                                                              │
│ Output contract: triage_items, escalations, draft_replies    │
│ [Preview]                                      [Start Run]   │
└──────────────────────────────────────────────────────────────┘
```

### 12.3 Scenario: Inventory Reorder Planner

**Preset ID:** `inventory-reorder-v1`

**User task:** Identify products at risk of stockout and draft purchase orders.

#### Parameters

| Name | Type | Default | Purpose |
|---|---|---|---|
| `task` | textarea | Create reorder recommendations for the next 14 days. | Main instruction |
| `planning_horizon_days` | number | 14 | Forecast window |
| `warehouse` | select | all | Scope |
| `budget_cents` | number | 2500000 | Purchase budget |
| `prefer_primary_supplier` | boolean | true | Supplier selection rule |

#### Input DB sketch

```text
products
- id TEXT PK
- sku TEXT
- name TEXT
- category TEXT
- unit_cost_cents INTEGER
- active BOOLEAN

warehouses
- id TEXT PK
- name TEXT
- region TEXT

inventory
- product_id TEXT -> products.id
- warehouse_id TEXT -> warehouses.id
- on_hand INTEGER
- allocated INTEGER
- reorder_point INTEGER
- safety_stock INTEGER

sales_forecast
- product_id TEXT
- warehouse_id TEXT
- date TEXT
- expected_units INTEGER

suppliers
- id TEXT PK
- name TEXT
- reliability_score INTEGER
- lead_time_days INTEGER

supplier_products
- supplier_id TEXT -> suppliers.id
- product_id TEXT -> products.id
- min_order_qty INTEGER
- unit_cost_cents INTEGER
- is_primary BOOLEAN
```

#### Output DB sketch

```text
stockout_risks
- id TEXT PK
- product_id TEXT
- warehouse_id TEXT
- risk_level TEXT
- projected_stockout_date TEXT
- explanation TEXT

purchase_orders
- id TEXT PK
- supplier_id TEXT
- warehouse_id TEXT
- status TEXT                  # draft | approved | rejected
- total_cents INTEGER
- rationale TEXT

purchase_order_lines
- id TEXT PK
- purchase_order_id TEXT
- product_id TEXT
- quantity INTEGER
- unit_cost_cents INTEGER
- rationale TEXT

budget_tradeoffs
- id TEXT PK
- product_id TEXT
- chosen BOOLEAN
- reason TEXT
```

#### ASCII UI sketch

```text
┌─ Inventory Reorder Planner ─────────────────────────────────┐
│ Horizon: [14] days       Warehouse: [All v]                 │
│ Budget:  [$ 25,000.00]   [x] Prefer primary suppliers       │
│                                                              │
│ Task                                                         │
│ ┌──────────────────────────────────────────────────────────┐ │
│ │ Create reorder recommendations for the next 14 days.     │ │
│ └──────────────────────────────────────────────────────────┘ │
│                                                              │
│ Seed shape                                                   │
│ products 75  inventory 225  forecasts 1050  suppliers 9     │
│                                                              │
│ [Generate Preview]                            [Start Run]    │
└──────────────────────────────────────────────────────────────┘
```

### 12.4 Scenario: Security Alert Investigation

**Preset ID:** `security-alert-v1`

**User task:** Correlate auth events and device logs to identify suspicious activity.

#### Parameters

| Name | Type | Default | Purpose |
|---|---|---|---|
| `task` | textarea | Investigate suspicious login activity and produce incident timelines. | Main task |
| `lookback_hours` | number | 48 | Time window |
| `severity_threshold` | select | medium | Which alerts to include |
| `include_low_confidence` | boolean | false | Noise tolerance |

#### Input DB sketch

```text
users
- id TEXT PK
- email TEXT
- department TEXT
- role TEXT
- mfa_enabled BOOLEAN

devices
- id TEXT PK
- user_id TEXT -> users.id
- hostname TEXT
- os TEXT
- managed BOOLEAN

auth_events
- id TEXT PK
- user_id TEXT
- occurred_at TEXT
- ip_address TEXT
- country TEXT
- user_agent TEXT
- success BOOLEAN
- mfa_challenge BOOLEAN

alerts
- id TEXT PK
- occurred_at TEXT
- alert_type TEXT
- severity TEXT
- user_id TEXT
- device_id TEXT
- description TEXT

ip_reputation
- ip_address TEXT PK
- risk_score INTEGER
- tags TEXT
```

#### Output DB sketch

```text
incidents
- id TEXT PK
- title TEXT
- severity TEXT
- confidence TEXT
- user_id TEXT
- summary TEXT
- recommended_action TEXT

evidence_events
- id TEXT PK
- incident_id TEXT
- source_table TEXT
- source_id TEXT
- occurred_at TEXT
- explanation TEXT

incident_timeline
- id TEXT PK
- incident_id TEXT
- occurred_at TEXT
- event_label TEXT
- event_detail TEXT
```

#### ASCII UI sketch

```text
┌─ Security Alert Investigation ──────────────────────────────┐
│ Lookback: [48] hours        Threshold: [Medium v]           │
│ [ ] Include low confidence evidence                         │
│                                                             │
│ The agent will inspect auth_events, alerts, devices, and    │
│ ip_reputation, then write incidents + evidence timelines.   │
│                                                             │
│ [Preview Prompt] [View Schema] [Start Run]                  │
└─────────────────────────────────────────────────────────────┘
```

### 12.5 Scenario: Data Quality Cleanup

**Preset ID:** `data-quality-v1`

**User task:** Detect malformed records, normalize values, and propose corrected rows.

#### Input DB sketch

```text
raw_contacts
- id TEXT PK
- full_name TEXT
- email TEXT
- phone TEXT
- company TEXT
- country TEXT
- created_at TEXT

raw_orders
- id TEXT PK
- contact_id TEXT
- order_total TEXT              # intentionally messy string
- currency TEXT
- order_date TEXT
- shipping_country TEXT

normalization_rules
- id TEXT PK
- field_name TEXT
- rule_type TEXT
- description TEXT
```

#### Output DB sketch

```text
data_quality_issues
- id TEXT PK
- source_table TEXT
- source_id TEXT
- field_name TEXT
- issue_type TEXT
- severity TEXT
- current_value TEXT
- explanation TEXT

proposed_corrections
- id TEXT PK
- issue_id TEXT
- proposed_value TEXT
- confidence TEXT
- rationale TEXT

clean_records
- id TEXT PK
- source_table TEXT
- source_id TEXT
- corrected_json TEXT
```

### 12.6 Scenario: Bug Bash Prioritizer

**Preset ID:** `bug-bash-v1`

#### Input DB sketch

```text
issues
- id TEXT PK
- title TEXT
- body TEXT
- status TEXT
- reported_by TEXT
- created_at TEXT
- component TEXT
- severity_label TEXT nullable

customers
- id TEXT PK
- name TEXT
- tier TEXT
- arr_cents INTEGER

issue_customer_impact
- issue_id TEXT
- customer_id TEXT
- impact_description TEXT

commits
- sha TEXT PK
- component TEXT
- message TEXT
- merged_at TEXT
```

#### Output DB sketch

```text
ranked_bugs
- id TEXT PK
- issue_id TEXT
- rank INTEGER
- severity TEXT
- customer_impact TEXT
- engineering_hint TEXT
- rationale TEXT

release_risks
- id TEXT PK
- component TEXT
- risk_level TEXT
- blocker_issue_ids TEXT
- recommendation TEXT
```

## 13. Prompt template design

Every preset should have a prompt template with these sections:

1. Mission.
2. Input DB schema summary.
3. Output DB contract.
4. User parameters.
5. Rules and constraints.
6. Success criteria.

Example for Invoice Audit:

```text
You are running inside a Claw/pi agent container.

Mission:
{{ task }}

Input database:
The file /data/input.db contains:
- customers(id, name, segment, account_manager, risk_level, preferred_contact_method)
- contacts(id, customer_id, name, email, role, is_primary)
- invoices(id, customer_id, invoice_number, amount_cents, currency, issued_on, due_on, paid_on, status, dispute_reason)
- payments(id, invoice_id, paid_on, amount_cents, method)
- notes(id, customer_id, created_at, author, body)

Output database:
Write your structured findings to /data/output.db using these tables:
- findings
- recommended_actions
- email_drafts
- agent_notes

Parameters:
- minimum_amount_cents = {{ minimum_amount_cents }}
- include_email_drafts = {{ include_email_drafts }}
- tone = {{ tone }}
- today = {{ today }}

Rules:
- Do not invent customers or invoices.
- Use invoice IDs as evidence.
- Ignore paid invoices.
- If an invoice is disputed, explain separately.
- If you cannot write to the output database, explain what you would write.

Success criteria:
- At least one row per high-priority overdue invoice in findings.
- Recommended actions are prioritized.
- Email drafts are present only when include_email_drafts is true.
```

## 14. Output DB writing: important open question

The current runtime mounts/uses input and output DB paths, but the agent’s actual tools and container environment determine whether `/data/output.db` is writable and whether the agent knows to write SQL. The preset launcher should therefore support two v1 modes:

### Mode A: agent writes output tables directly

The prompt instructs the agent to write rows to output tables. This is ideal when tools include SQLite write access.

### Mode B: agent reports structured JSON/markdown, backend later imports it

The prompt instructs the agent to produce structured output in messages. A later parser/importer writes to output tables. This is safer when agent write tools are not guaranteed.

Recommended v1: design the output schema now, but do not rely on complete agent writes for correctness. Show run logs and output DB path first; add output table viewer/importer later.

## 15. Backend implementation phases

### Phase 0 — Ticket/task baseline

- Create this design doc, diary, and tasks.
- Relate current dashboard files.
- Upload design to reMarkable.

### Phase 1 — Preset types and catalog

- Add `internal/presets/types.go`.
- Add `internal/presets/catalog.go`.
- Implement `List`, `Get`, and validation helpers.
- Add 3 scenario definitions:
  - invoice audit,
  - support triage,
  - inventory reorder.
- Tests:
  - all preset IDs unique,
  - parameters validate,
  - default params normalize.

### Phase 2 — SQLite materializer

- Add `internal/presets/materializer.go`.
- Add safe schema/table creation helpers.
- Create input and output DB files under `.claw-runs/preset-runs/{runID}/`.
- Write provenance metadata.
- Tests:
  - DB files created,
  - expected tables exist,
  - seed row counts match,
  - output schema includes existing run tables plus scenario tables.

### Phase 3 — HTTP APIs

- Add `internal/api/dashboard_presets.go`.
- Mount:
  - `GET /api/dashboard/presets`,
  - `GET /api/dashboard/presets/{id}`,
  - `POST /api/dashboard/presets/{id}/preview`,
  - `POST /api/dashboard/presets/{id}/start`.
- The start endpoint materializes DBs and then calls existing dashboard start command.
- Tests:
  - list returns presets,
  - preview renders prompt,
  - start returns accepted session response,
  - bad params return 400.

### Phase 4 — Frontend API and MSW

- Add TypeScript types for presets.
- Extend RTK Query API.
- Add MSW fixtures and handlers.
- Storybook stories for preset cards, parameter fields, preview panel.

### Phase 5 — Scenario launcher UI

- Replace or augment `StartRunForm` with `ScenarioLauncher`.
- Keep advanced raw DB path mode.
- Add preset picker, dynamic parameter form, preview, start button.
- On start, select the new run and subscribe to its session.

### Phase 6 — Output inspection v2

- Add optional output table list/read endpoints.
- Add UI tabs for “Timeline” and “Output Tables”.
- Add CSV/JSON download actions.

## 16. Testing strategy

### 16.1 Backend unit tests

```text
internal/presets/catalog_test.go
- IDs unique
- required fields populated
- parameter defaults valid

internal/presets/materializer_test.go
- creates input/output DB files
- input schema exists
- seed data exists
- output schema exists
- provenance metadata exists

internal/api/dashboard_presets_test.go
- list endpoint
- detail endpoint
- preview endpoint
- start endpoint calls dashboard service path
```

### 16.2 Frontend tests/stories

Storybook scenarios:

- Empty catalog error state.
- Invoice Audit happy path.
- Invalid params (missing task).
- Preview panel with rendered prompt.
- Advanced raw paths mode.
- Start pending/loading state.
- Start error state.

### 16.3 Manual smoke test

```bash
# start backend + web
devctl up --force --timeout 900s

# list presets
curl -s http://127.0.0.1:8787/api/dashboard/presets | jq

# preview invoice scenario
curl -s -X POST http://127.0.0.1:8787/api/dashboard/presets/invoice-audit-v1/preview \
  -H 'Content-Type: application/json' \
  -d '{"parameters":{"task":"Find overdue invoices above $500.","minimum_amount_cents":50000}}' | jq

# start scenario
curl -s -X POST http://127.0.0.1:8787/api/dashboard/presets/invoice-audit-v1/start \
  -H 'Content-Type: application/json' \
  -d '{"parameters":{"task":"Find overdue invoices above $500.","minimum_amount_cents":50000},"pi_mode":"rpc"}' | jq
```

## 17. Security and safety considerations

- Do not accept arbitrary SQL from the browser in v1.
- Parameter values must be validated by preset definitions.
- Generated DB paths must stay under the configured runs directory.
- Use `filepath.Clean` and verify the resulting path has the expected prefix.
- Prompt templates should escape/render user values safely, especially multi-line task text.
- If allowing uploaded seed files later, validate file type and size.
- Keep generated DBs local; do not expose arbitrary file download endpoints without path guards.

## 18. UX principles

- The user should select a scenario by outcome, not by database file.
- The form should explain what data exists and what output is expected.
- The UI should show generated DB paths after preview/start for debuggability.
- Advanced users can still enter paths manually.
- Preset parameter defaults should make “click Start” work for demos.
- Each scenario should include a small “What the agent should do” explanation.

## 19. ASCII screen: full launcher in DashboardShell

```text
┌────────────────────────────────────────────────────────────────────────────┐
│ CLAW DASHBOARD                                                WS hydrated │
├──────────────────────┬─────────────────────────────────────────────────────┤
│ SCENARIOS            │ New Agent Run                                       │
│                      │                                                     │
│ [Finance]            │ ┌─ Preset ────────────────────────────────────────┐ │
│  ▶ Invoice Audit     │ │ Invoice Audit                                    │ │
│    Expense Audit     │ │ Find overdue invoices and draft next actions.    │ │
│                      │ └─────────────────────────────────────────────────┘ │
│ [Support]            │                                                     │
│    Support Triage    │ Task                                                │
│                      │ ┌─────────────────────────────────────────────────┐ │
│ [Ops]                │ │ Find overdue invoices above $500 and draft      │ │
│    Inventory Reorder │ │ next actions for account managers.              │ │
│                      │ └─────────────────────────────────────────────────┘ │
│ Recent runs          │                                                     │
│ ■ invoice...running  │ Minimum amount [$500.00        ]                   │
│ □ support...done     │ [x] Include email drafts                           │
│                      │ Tone [Professional v]                              │
│                      │                                                     │
│                      │ ┌─ Preview ───────────────────────────────────────┐ │
│                      │ │ input: customers 25, invoices 120, notes 80     │ │
│                      │ │ output: findings, recommended_actions, drafts   │ │
│                      │ │ prompt: 1,842 chars                             │ │
│                      │ └─────────────────────────────────────────────────┘ │
│                      │                                                     │
│                      │ [Advanced paths ▸]    [Preview] [Start Run]        │
└──────────────────────┴─────────────────────────────────────────────────────┘
```

## 20. ASCII screen: preset catalog cards

```text
┌─ Choose a scenario ──────────────────────────────────────────┐
│                                                              │
│ ┌─────────────────────┐ ┌─────────────────────┐             │
│ │ Invoice Audit       │ │ Support Triage      │             │
│ │ Finance             │ │ Customer support    │             │
│ │ customers+invoices  │ │ tickets+known issues│             │
│ │ Output: actions     │ │ Output: draft replies│            │
│ │ [Use preset]        │ │ [Use preset]        │             │
│ └─────────────────────┘ └─────────────────────┘             │
│                                                              │
│ ┌─────────────────────┐ ┌─────────────────────┐             │
│ │ Inventory Reorder   │ │ Security Alerts     │             │
│ │ Retail/Ops          │ │ Security            │             │
│ │ stock+suppliers     │ │ auth+device events  │             │
│ │ [Use preset]        │ │ [Use preset]        │             │
│ └─────────────────────┘ └─────────────────────┘             │
└──────────────────────────────────────────────────────────────┘
```

## 21. ASCII screen: output contract panel

```text
┌─ Output contract: Invoice Audit ─────────────────────────────┐
│ The agent should populate these tables in output.db.         │
│                                                              │
│ findings                                                     │
│   id, severity, customer_id, invoice_id, title, explanation  │
│                                                              │
│ recommended_actions                                          │
│   id, finding_id, action_type, priority, owner, action_text  │
│                                                              │
│ email_drafts                                                 │
│   id, action_id, to_email, subject, body, tone               │
│                                                              │
│ agent_notes                                                  │
│   id, run_id, note_type, body                                │
│                                                              │
│ [Copy schema summary] [Close]                                │
└──────────────────────────────────────────────────────────────┘
```

## 22. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Presets become hard to add | Keep one scenario per Go file and shared helper functions. |
| Agent ignores output schema | Include strict prompt section; later add output validation/importer. |
| Generated DB paths escape runs dir | Path-clean and prefix-check every generated path. |
| UI grows too complex | Start with 3 presets and a generic parameter renderer. |
| Seed data becomes unrealistic | Add scenario-specific seed generators with edge cases. |
| Output DB combines runtime logs and scenario results | Prefix/provenance tables clearly; document table ownership. |

## 23. Recommended first implementation slice

The fastest useful slice is:

1. Add `internal/presets` with only `invoice-audit-v1`.
2. Add `GET /api/dashboard/presets` and `POST /api/dashboard/presets/{id}/start`.
3. Add frontend `ScenarioLauncher` replacing the raw `StartRunForm` default.
4. Keep advanced raw path mode.
5. Add Storybook/MSW story for Invoice Audit.
6. Validate a run reaches the existing streaming dashboard timeline.

This creates a compelling demo while proving the architecture. Add Support Triage and Inventory Reorder after the first scenario works end-to-end.
