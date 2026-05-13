---
Title: Graphic Designer Getting Started Guide
Ticket: CLAW-DASHBOARD-PRESET-UI
Status: active
Topics:
    - dashboard
    - frontend
    - react
    - storybook
    - os-core
    - presets
    - scenarios
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/01-database-presets-and-scenario-launcher-design.md
      Note: |-
        Backend/product design for presets, scenarios, APIs, and schema sketches
        Backend/product design source for presets and schemas
    - Path: web/.storybook/preview.tsx
      Note: |-
        Storybook theme/MSW setup; wraps stories in data-widget hypercard theme-macos1
        Storybook MSW and macos1 theme setup
    - Path: web/src/App.tsx
      Note: |-
        Main React app wrapper; applies hypercard/macos1 theme and wires wsManager
        Main themed React app wrapper
    - Path: web/src/app/macos1-bridge.css
      Note: |-
        App-specific bridge from os-core macos1 tokens to dashboard component classes
        macos1 app-specific bridge CSS
    - Path: web/src/components/molecules/StartRunForm/StartRunForm.tsx
      Note: |-
        Existing raw run-start form; should become advanced mode or reference behavior
        Existing raw path run form to preserve as advanced mode
    - Path: web/src/components/organisms/DashboardShell/DashboardShell.tsx
      Note: |-
        Main dashboard layout where ScenarioLauncher will be integrated
        Main UI integration point for scenario launcher
    - Path: web/src/services/dashboardApi.ts
      Note: |-
        RTK Query API slice to extend with preset endpoints
        RTK Query API slice to extend
    - Path: web/src/services/msw/fixtures.ts
      Note: |-
        Shared Storybook/MSW fixture source
        Shared frontend fixtures to extend with preset mocks
ExternalSources: []
Summary: Getting started guide for graphic designer/front-end implementer working on the preset scenario launcher UI.
LastUpdated: 2026-05-13T00:00:00Z
WhatFor: Help the designer quickly understand the current React/Storybook/os-core setup, visual constraints, component organization, and first useful tasks.
WhenToUse: Read before making UI changes for the preset/scenario launcher.
---


# Graphic Designer Getting Started Guide

## 1. Welcome and mission

You are designing and implementing the UI for the **Agent Dashboard Preset Launcher**. The backend team is adding a preset system that can create SQLite input/output databases for repeatable agent tasks. Your UI should make that feel simple and tangible: pick a scenario, fill a small task form, preview what will be generated, and start a streaming agent run.

The current dashboard already has a working React app, Redux state, RTK Query, MSW mocks, Storybook, and a retro macOS1 visual theme from `@go-go-golems/os-core`. Your job is not to invent a new design system. Your job is to extend the current dashboard in the same visual language and make the preset launcher easy to understand.

Think of the launcher as a “mission control card” for creating a run:

```text
Choose scenario → fill parameters → preview DBs/prompt → start run → watch timeline
```

## 2. Where to work

Repository root:

```bash
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
```

Frontend root:

```bash
web/
```

Useful commands:

```bash
# Run Storybook only; does not require backend
devctl up --profile storybook --force --timeout 300s

# Or manually
cd web
pnpm install
pnpm storybook --port 6009

# Typecheck
cd web
npx tsc --noEmit

# Production build check
cd web
pnpm build
```

Storybook URL:

```text
http://127.0.0.1:6009
```

Full app dev URL when fullstack is running:

```bash
devctl up --force --timeout 900s
```

```text
http://127.0.0.1:5173
```

## 3. Current frontend architecture

### 3.1 Main app files

```text
web/src/App.tsx
web/src/main.tsx
web/src/store/store.ts
web/src/store/dashboardSlice.ts
web/src/ws/wsManager.ts
web/src/services/dashboardApi.ts
web/src/services/msw/fixtures.ts
web/src/services/msw/handlers.ts
```

`App.tsx` wraps the dashboard in:

```tsx
<div data-widget="hypercard" className="theme-macos1">
  ...
</div>
```

That wrapper is required for the os-core theme tokens to apply.

### 3.2 Component organization

Components follow an atomic-ish structure:

```text
web/src/components/atoms/ComponentName/
  ComponentName.tsx
  ComponentName.css
  ComponentName.stories.tsx
  index.ts

web/src/components/molecules/ComponentName/
  ComponentName.tsx
  ComponentName.css
  ComponentName.stories.tsx
  index.ts

web/src/components/organisms/ComponentName/
  ComponentName.tsx
  ComponentName.css
  ComponentName.stories.tsx
  index.ts
```

Do the same for all new preset UI components.

### 3.3 Existing components to inspect first

Start here:

```text
web/src/components/organisms/DashboardShell/DashboardShell.tsx
web/src/components/molecules/StartRunForm/StartRunForm.tsx
web/src/components/molecules/RunCard/RunCard.tsx
web/src/components/organisms/Timeline/Timeline.tsx
```

Then inspect stories:

```text
web/src/components/organisms/DashboardShell/DashboardShell.stories.tsx
web/src/components/molecules/StartRunForm/StartRunForm.stories.tsx
```

## 4. Theme and visual design rules

The UI uses `@go-go-golems/os-core` macOS1/HyperCard theme.

Theme imports are in:

```text
web/src/main.tsx
web/.storybook/preview.tsx
```

The app-specific bridge lives at:

```text
web/src/app/macos1-bridge.css
```

### 4.1 Use theme tokens, not hardcoded colors

Use CSS variables like:

```css
color: var(--hc-color-fg, #000);
background: var(--hc-color-bg, #fff);
border: 2px solid var(--hc-color-border, #000);
font-family: var(--hc-font-family, monospace);
```

Avoid:

```css
color: #e2e8f0;
background: #0f172a;
border-radius: 8px;
```

### 4.2 Visual style marks

The visual language should feel like classic macOS/HyperCard:

- mostly black and white,
- square corners,
- 2px black borders for primary panels,
- 1px borders for inner table grid lines when needed,
- minimal color, used only for status/error hints,
- dense but readable spacing,
- pixel-ish shadows where appropriate,
- text that feels like Geneva/Chicago/Monaco.

### 4.3 Controls

Buttons should usually look like:

```css
[data-part="btn"],
.my-button {
  font-family: var(--hc-font-family, monospace);
  background: var(--hc-btn-bg, #fff);
  color: var(--hc-btn-fg, #000);
  border: var(--hc-btn-border, 2px solid #000);
  padding: var(--hc-btn-padding, 3px 10px);
  box-shadow: var(--hc-btn-shadow, 1px 1px 0 #000);
  border-radius: 0;
}
```

Inputs should use:

```css
border: 2px solid var(--hc-color-border, #000);
background: var(--hc-color-bg, #fff);
color: var(--hc-color-fg, #000);
box-shadow: 1px 1px 0 var(--hc-color-border, #000);
```

## 5. The UI you are building

The user should not have to know what SQLite files to create. They should see a guided launcher.

### 5.1 Conceptual layout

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

### 5.2 Main user flow

1. User opens dashboard.
2. User sees scenario cards/categories.
3. User selects “Invoice Audit”.
4. Parameter form appears with useful defaults.
5. User edits the task/threshold/tone.
6. User clicks “Preview”.
7. UI shows generated prompt summary, input tables, output tables.
8. User clicks “Start Run”.
9. UI selects the returned run and timeline starts streaming.

## 6. Backend contract assumption for design work

The backend implementation is in a separate ticket. Until it lands, use MSW mocks with this intended shape.

### 6.1 List presets

```http
GET /api/dashboard/presets
```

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
        }
      ],
      "outputTables": ["findings", "recommended_actions", "email_drafts", "agent_notes"]
    }
  ]
}
```

### 6.2 Preview preset

```http
POST /api/dashboard/presets/invoice-audit-v1/preview
```

```json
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
    "tables": ["findings", "recommended_actions", "email_drafts", "agent_notes"]
  }
}
```

### 6.3 Start preset run

```http
POST /api/dashboard/presets/invoice-audit-v1/start
```

Response:

```json
{
  "sessionId": "run_20260513_invoice_audit",
  "runId": "run_20260513_invoice_audit",
  "accepted": true,
  "status": "starting",
  "preset": {
    "id": "invoice-audit-v1",
    "version": "1.0.0",
    "inputDbPath": ".claw-runs/preset-runs/run_x/input.db",
    "outputDbPath": ".claw-runs/preset-runs/run_x/output.db"
  }
}
```

## 7. Components to build

### 7.1 ScenarioCard

Purpose: show one scenario in a selectable card.

Props sketch:

```ts
type ScenarioCardProps = {
  preset: PresetSummary;
  selected?: boolean;
  disabled?: boolean;
  onSelect?: (id: string) => void;
};
```

States:

- default,
- hover,
- selected,
- disabled/coming soon,
- loading skeleton (optional).

### 7.2 ParameterField

Purpose: render a form control from backend parameter spec.

Supported types:

- `string`
- `textarea`
- `number`
- `boolean`
- `select`
- `multiselect` later
- `date`

Props sketch:

```ts
type ParameterFieldProps = {
  spec: ParameterSpec;
  value: unknown;
  error?: string;
  onChange: (name: string, value: unknown) => void;
};
```

### 7.3 PresetPreview

Purpose: show what will be generated.

Should show:

- input DB table names + row counts,
- output DB contract table names,
- rendered prompt preview/collapsible code,
- warnings,
- generated path placeholders.

### 7.4 ScenarioLauncher

Purpose: complete preset start flow.

Owns local form state:

- selected preset id,
- parameter values,
- preview result,
- validation errors,
- start pending state.

It should not store every keystroke in Redux.

## 8. Storybook expectations

Every new component gets stories. Storybook is the designer’s primary workspace.

Minimum stories:

```text
Molecules/ScenarioCard
- Default
- Selected
- Disabled
- LongDescription

Molecules/ParameterField
- Textarea
- Number
- Boolean
- Select
- Error

Organisms/PresetPreview
- Empty
- Loading
- InvoiceAuditPreview
- WithWarnings

Organisms/ScenarioLauncher
- InvoiceAuditHappyPath
- EmptyCatalog
- PreviewError
- StartError
- Mobile

Organisms/DashboardShell
- WithScenarioLauncher
- ScenarioLauncherMobile
```

## 9. MSW workflow

Use MSW first. Do not wait for backend implementation.

Existing files:

```text
web/src/services/msw/fixtures.ts
web/src/services/msw/handlers.ts
```

Add preset fixtures there, or create a new file if it becomes large:

```text
web/src/services/msw/presetFixtures.ts
```

Keep fixtures realistic and shared across stories.

## 10. Design checklist

Before a UI commit, check:

- [ ] No hardcoded dark theme colors.
- [ ] Uses `var(--hc-*)` tokens.
- [ ] Square corners unless there is an explicit theme reason.
- [ ] Storybook story exists.
- [ ] Mobile/narrow viewport checked.
- [ ] Loading/error/empty states are designed.
- [ ] Form labels are understandable without backend knowledge.
- [ ] Advanced raw DB path mode remains available somewhere.
- [ ] TypeScript passes.

## 11. How to review visually

Use Storybook and screenshots. If using the VLM helper, include all context because the VLM has no memory. Example:

```bash
PINOCCHIO_PROFILE=gpt-5-low pinocchio code professional \
  --images dashboard-before.png,dashboard-after.png \
  "Compare these Storybook screenshots of the preset launcher before and after the visual polish. Focus on macos1 consistency, layout clarity, and form usability."
```

Or use the agent image question tool if available.

## 12. First useful work package

If you only do one thing first, do this:

1. Add mock preset fixtures for Invoice Audit.
2. Add `ScenarioCard` stories.
3. Add `ParameterField` stories.
4. Add a static `ScenarioLauncher` story that does not call the backend yet.

This gives everyone visual marks before backend APIs are ready.

## 13. Parallel work contract

Backend ticket: `CLAW-DASHBOARD-DB-PRESETS`

Frontend ticket: `CLAW-DASHBOARD-PRESET-UI`

The frontend can proceed using MSW. When backend contracts land, update the fixtures and API hooks to match real JSON. If the backend changes field names, prefer updating fixture/types once rather than adding compatibility shims throughout components.
