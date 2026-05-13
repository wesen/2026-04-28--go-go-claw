# Changelog

## 2026-05-13

- Initial workspace created


## 2026-05-13

Step 1: Created UI-only ticket, task plan, diary, and graphic designer getting started guide

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-PRESET-UI--agent-dashboard-preset-launcher-ui/design/01-graphic-designer-getting-started-guide.md — Designer onboarding guide
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-PRESET-UI--agent-dashboard-preset-launcher-ui/tasks.md — UI-only task phases


## 2026-05-13

Steps 2-3: Built complete preset UI component library (types, MSW fixtures/handlers, ScenarioCard, ParameterField, PresetPreview, ScenarioLauncher), added RTK Query preset hooks, integrated into DashboardShell with split layout. Fixed card text wrapping and contrast issues. Commits: 8876a20, 1369345

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/App.tsx — RTK Query + WS wiring
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ParameterField/ParameterField.tsx — ParameterField molecule
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ScenarioCard/ScenarioCard.tsx — ScenarioCard molecule
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/DashboardShell/DashboardShell.tsx — Split layout integration
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/PresetPreview/PresetPreview.tsx — PresetPreview organism
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/ScenarioLauncher/ScenarioLauncher.tsx — ScenarioLauncher organism
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/dashboardApi.ts — RTK Query preset hooks
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/msw/presetFixtures.ts — MSW preset fixtures
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/msw/presetHandlers.ts — MSW preset handlers
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/types/presets.ts — Preset TypeScript types


## 2026-05-13

Step 4: Verified protobuf migration — all UI components work with generated protobuf types (PresetSummary, ParameterSpec, PreviewResult, etc). RTK Query uses fromJson transformResponse. MSW fixtures use protobuf schemas. Added fieldErrors display in PresetPreview. Commit: 2d5ef43

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/PresetPreview/PresetPreview.tsx — Now shows protobuf fieldErrors on invalid preview
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/dashboardApi.ts — RTK Query with fromJson transformResponse for protobuf endpoints
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/msw/presetFixtures.ts — MSW fixtures using fromJson/toJson with protobuf schemas
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/types/presets.ts — Re-exports protobuf generated types with UI aliases and helpers

