---
Title: Diary
Ticket: CLAW-DASHBOARD-TIMELINE-UX
Status: active
Topics:
    - dashboard
    - frontend
    - protobuf
    - sessionstream
    - ux
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Chronological diary for the dashboard timeline UX and sessionstream protobuf polish ticket."
LastUpdated: 2026-05-14T16:35:00-04:00
WhatFor: "Use this to understand what was investigated, what was documented, what failed, and how to continue implementing the visual fixes."
WhenToUse: "Before resuming CLAW-DASHBOARD-TIMELINE-UX."
---

# Diary

## Goal

This diary records creation of the `CLAW-DASHBOARD-TIMELINE-UX` ticket and the first design pass for fixing visual timeline issues after the dashboard RPC/protobuf cutover.

## Step 1: Create the timeline UX ticket and implementation guide

The first step was to turn the reported UI problems into a durable docmgr ticket with a concrete implementation plan. The user’s issues all point at one connected subsystem: live pi RPC frames arrive in the right sequence, but the frontend currently normalizes them into kind buckets and then renders those buckets in a fixed kind order. That breaks interleaving, makes tool calls feel detached from results, and hides useful frame fields such as `args`.

I created a ticket, wrote a detailed intern-facing guide, added a task list, and captured evidence from the real inventory reorder run. The guide explains the whole path from pi RPC JSONL frames through Go frame mapping, sessionstream projection, protobuf WebSocket transport, TypeScript normalization, Redux ordering, and React card rendering.

### Prompt Context

**User prompt (verbatim):** "Issues I see:

- render thinking blocks as markdown and leave them expanded as default
- print date / time in the headers of the individual blocks
- use th eproper order of blocks, for interleaving thinking and tool calls / results and messages and all that.
- the code block css has weird underlines that make the text hard to read
- show tool call arguments and group the tool call to match the tool call results
- not sure what show raw frame does (?)
- the sidebar should not overlap the main timeline, the main timeline needs to shrink to its available size

Create a new docmgr ticket for addressing all these visual issues and sessionstream protobuf stuff.

You can look at this session for example to see if you can track what is going on:

 {"message":{"messageId":"054458c2b30445988bcebfbcdb5cd85e","runId":"inventory-reorder-v1-20260514T194913.819471434","role":"assistant","text":"All results have been written to `/data/output.db`. Here' ...

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

Keep a diary as you work"

**Assistant interpretation:** Create a new docmgr ticket for dashboard timeline visual fixes, investigate the referenced inventory reorder run enough to explain likely causes, write a detailed implementation guide for an intern, upload it to reMarkable, and maintain a diary.

**Inferred user intent:** The user wants the next implementer to fix the live dashboard transcript rendering correctly rather than applying isolated cosmetic patches. The design needs to connect UI symptoms to sessionstream protobuf ordering, RPC frame mapping, tool grouping, and layout constraints.

### What I did

- Created docmgr ticket `CLAW-DASHBOARD-TIMELINE-UX` with title `Dashboard timeline visual fixes and sessionstream protobuf polish`.
- Added design document `ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md`.
- Added diary document `ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md`.
- Replaced the placeholder task list with phased implementation tasks.
- Inspected frontend files that shape timeline rendering and layout:
  - `web/src/App.tsx`
  - `web/src/store/dashboardSlice.ts`
  - `web/src/types/dashboard.ts`
  - `web/src/ws/snapshotMapping.ts`
  - `web/src/ws/uiEventMapping.ts`
  - `web/src/components/organisms/Timeline/Timeline.tsx`
  - `web/src/components/molecules/ThinkingCard/ThinkingCard.tsx`
  - `web/src/components/molecules/ToolCard/ToolCard.tsx`
  - `web/src/components/atoms/CollapsibleCode/CollapsibleCode.css`
  - `web/src/components/organisms/DebugPane/DebugPane.css`
- Inspected backend files that map and project RPC frames:
  - `internal/dashboard/frame_mapper.go`
  - `internal/dashboard/projector.go`
  - `proto/claw/dashboard/v1/dashboard.proto`
- Investigated the referenced run at `.claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/`.
- Queried `output.db` and found detailed RPC events in the `rpc_events` table.
- Added source evidence at `sources/01-inventory-reorder-rpc-evidence.md`.

### Why

- The UI symptoms have a shared root: the dashboard needs to preserve event order and entity grouping after protobuf/sessionstream normalization.
- A new intern needs to understand the full system boundary before changing React components, because the correct fix may require mapper, projector, WebSocket, Redux, and CSS changes.
- The referenced run provides real evidence that tool frames include `args`, while the current Go mapper only checks `input`, `arguments`, and `command`.

### What worked

- The docmgr ticket and design/reference documents were created successfully.
- The real run artifacts existed locally.
- The `rpc_events` table clearly showed the interleaved stream and real tool frames.
- The frontend code confirmed that `App.tsx` currently renders entities by `RENDER_ORDER`, which explains incorrect block order.
- The code inspection identified likely implementation targets for each user-visible issue.

### What didn't work

- The first attempt to query RPC event counts used the wrong column name:
  - Command: `sqlite3 ... "select type, count(*) from rpc_events group by type order by count(*) desc;"`
  - Error: `Error: in prepare, no such column: type`
- The correct column is `event_type`, as shown by `.schema rpc_events`.
- `session.jsonl` did not contain the detailed RPC frame types expected for this debugging task; it contained high-level session entries. The detailed stream was in `output.db.rpc_events`.

### What I learned

- The inventory reorder run had `1264` `message_update` frames, `818` `extension_ui_request` frames, `13` tool starts, and `13` tool ends.
- Real tool start frames use `args`, for example `"args":{"command":"sqlite3 /data/input.db \".schema\""}`.
- The current frontend type `TimelineEntity` does not preserve UI event ordinals, so the selected-run timeline cannot sort by the true live sequence after normalization.
- The current `DebugPane` uses `position: fixed`, which explains why it can overlay the timeline instead of shrinking available space.

### What was tricky to build

- The main tricky point was distinguishing three different order concepts: RPC database row order, sessionstream UI event ordinal, and frontend per-kind insertion order. The symptoms are visual, but the fix is not purely CSS. If the implementation only changes component order constants, later tool updates can still jump around or remain grouped incorrectly.
- Another tricky point was that tool grouping is already conceptually correct in the protobuf model because `ClawToolExecutionEntity` is keyed by `toolCallId`; the visible problem is likely a combination of mapper input extraction (`args` not captured) and frontend ordering metadata, not a need for a completely new tool entity type.

### What warrants a second pair of eyes

- The recommendation to use frontend-only `firstOrdinal`/`lastOrdinal` should be reviewed against current sessionstream snapshot semantics. If snapshots can expose true per-entity ordinals, the cleaner long-term fix is to use those rather than infer order in the frontend.
- Any schema-level protobuf changes should be reviewed carefully because the project intentionally separates generated wire types from Redux/view types.
- Layout changes should be checked in Storybook and in a real browser because long code blocks can defeat flex/grid shrink behavior unless `min-width: 0` is applied at the right containers.

### What should be done in the future

- Implement the phases in `tasks.md`.
- Add a replay fixture based on the inventory reorder RPC sequence so ordering can be tested without rerunning a live agent.
- Consider a later backend/sessionstream change to persist entity first/last ordinals in snapshots if reconnect ordering remains insufficient.

### Code review instructions

- Start with the design guide and the source evidence file.
- For backend work, review `internal/dashboard/frame_mapper.go` first, especially `parseToolFrame` and handling of `args`.
- For frontend order work, review `web/src/App.tsx`, `web/src/store/dashboardSlice.ts`, and `web/src/types/dashboard.ts`.
- For rendering work, review `ThinkingCard`, `ToolCard`, `CollapsibleCode`, `Timestamp`, `Timeline`, `DebugPane`, and `DashboardShell`.
- Validate with:
  - `go test ./internal/dashboard ./internal/api`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `cd web && pnpm build`
  - a browser run at `http://127.0.0.1:5173` with the debug pane open.

### Technical details

Useful evidence commands:

```bash
cd /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
sqlite3 .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db ".schema rpc_events"
sqlite3 .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db \
  "select event_type, count(*) from rpc_events group by event_type order by count(*) desc;"
sqlite3 -json .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db \
  "select id,event_type,raw_json from rpc_events where event_type like 'tool_execution_%' limit 12;"
```

## Step 2: Validate docmgr hygiene and upload the guide to reMarkable

After writing the guide and evidence notes, I ran `docmgr doctor` on the new ticket. The first validation pass found two hygiene issues: `ux` was not yet in the ticket vocabulary, and the manually created evidence source file had no docmgr frontmatter. I fixed both issues, reran the doctor check, and then uploaded the guide bundle to reMarkable.

The uploaded bundle includes the implementation guide, the inventory reorder RPC evidence note, and this diary. It is available on reMarkable at `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX` as `CLAW_DASHBOARD_TIMELINE_UX_GUIDE.pdf`.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Validate the ticket documentation and publish the new guide to reMarkable for review.

**Inferred user intent:** The user wants the implementation plan to be available both in the repository ticket workspace and on the reading device.

### What I did

- Ran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.
- Added vocabulary topic `ux` with `docmgr vocab add --category topics --slug ux --description "User experience and visual interaction design"`.
- Added docmgr frontmatter to `sources/01-inventory-reorder-rpc-evidence.md`.
- Reran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30` successfully.
- Uploaded a bundle with `remarquee upload bundle` to `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### Why

- Ticket documentation should pass docmgr validation so future searches, vocabulary filters, and frontmatter tools work reliably.
- The user explicitly requested upload to reMarkable.

### What worked

- `docmgr doctor` passed after the vocabulary/frontmatter fixes.
- `remarquee upload bundle` completed successfully and printed `OK: uploaded CLAW_DASHBOARD_TIMELINE_UX_GUIDE.pdf -> /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### What didn't work

- Initial `docmgr doctor` reported:
  - `Unknown vocabulary value for Topics`, value `ux`.
  - `YAML/frontmatter syntax error`, because `sources/01-inventory-reorder-rpc-evidence.md` had no frontmatter delimiters.

### What I learned

- Manually created files under a docmgr ticket should still receive frontmatter if they are intended to be tracked as documentation artifacts.
- `ux` was a useful topic for this ticket but had not been seeded in the local vocabulary.

### What was tricky to build

- The main issue was doc hygiene rather than content. The ticket creation command accepted `ux` as a topic, but the doctor check correctly treated it as out-of-vocabulary until explicitly added. This means future agents should run `docmgr doctor` after creating new topic combinations.

### What warrants a second pair of eyes

- Review whether `ux` should remain in the shared vocabulary or whether this repo prefers more specific topics such as `frontend` and `dashboard` only.

### What should be done in the future

- Commit the new ticket workspace and vocabulary change if the ticket is accepted.
- Implement the phases in `tasks.md`.

### Code review instructions

- Review the uploaded guide source at `design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md`.
- Confirm the evidence note accurately represents the inventory reorder run before using it as a test fixture.
- Validate docs with `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/sources/01-inventory-reorder-rpc-evidence.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md \
  --name "CLAW DASHBOARD TIMELINE UX GUIDE" \
  --remote-dir "/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX" \
  --toc-depth 2 \
  --non-interactive
```

## Step 3: Add a ruthless sessionstream cleanup guide

After the user clarified that sessionstream has been updated and should remain a general-purpose library usable by Claw, Pinocchio web-chat, and CoinVault, I added a second design document focused on cleanup. This document treats Claw's `internal/dashboard/ws_proto.go` as a temporary duplicate that should now be removed in favor of `sessionstream/pkg/sessionstream/transport/ws.Server`.

The guide is intentionally not a compatibility plan. It identifies the local WebSocket adapter, old inline polling UI, `/v1/runs` HTTP routes, `--disable-dashboard`, nil-dashboard behavior, and duplicate frontend API modules as cleanup targets. It keeps the distinction between deleting legacy dashboard complexity and preserving useful current artifacts such as pi RPC JSON input, runtime evidence tables, preset output tables, and the sessionstream hydration DB.

### Prompt Context

**User prompt (verbatim):** "ok, make a proper cleanup document now that we have the new sessionsteram, ruthlessly remove legacy and complexity. we dont need backwards compatibility or legacy wrappers. Store as design + implementation guide in the ticket and upload to tablet."

**Assistant interpretation:** Create a new design/implementation guide in the existing ticket that explains how to remove Claw-local legacy transport and compatibility code now that sessionstream provides the generic protobuf transport, then upload it to reMarkable.

**Inferred user intent:** The user wants a clear cleanup mandate that keeps sessionstream general-purpose and avoids accumulating app-specific wrappers or backwards-compatibility paths.

### What I did

- Added design document `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.
- Compared the desired Claw architecture against the updated sessionstream transport, Pinocchio web-chat wiring, and CoinVault wiring.
- Defined a strict delete list:
  - `internal/dashboard/ws_proto.go`
  - `internal/dashboard/ws_proto_test.go`
  - inline `indexHTML`/`appJS` polling UI
  - `/v1/runs` polling API routes
  - `--disable-dashboard`
  - nil-dashboard fallback behavior
  - unused duplicate frontend dashboard API modules
- Defined a keep list:
  - pi RPC JSON frame handling
  - runtime output DB where still needed for evidence and preset results
  - sessionstream hydration DB
  - preset protobuf APIs
  - dashboard start API where still needed
- Wrote phased implementation instructions and acceptance criteria.

### Why

- The local sessionstream now provides the protobuf WebSocket transport that Claw previously duplicated locally.
- Keeping both `ws_proto.go` and the generic sessionstream transport would create two transport implementations with the same job.
- The old polling UI and `/v1/runs` routes force future developers to preserve two dashboard models even though the product direction is sessionstream/protobuf.

### What worked

- The updated sessionstream code clearly supports the target architecture: generated `ClientFrame`/`ServerFrame`, `Any` payload packing, real snapshot entity ordinals, and hydration buffering.
- Pinocchio web-chat and CoinVault provide concrete reference implementations that use `wstransport.NewServer` without app-specific WebSocket adapters.

### What didn't work

- No code was changed in this step; this is a design/cleanup guide only.
- The Claw repo still contains the cleanup targets until the implementation phases are executed.

### What I learned

- The latest sessionstream has moved beyond the earlier gap that justified Claw's local `ws_proto.go` adapter.
- CoinVault demonstrates the right way to keep app-specific authorization outside the generic transport: wrap only the `SnapshotProvider`, not the whole WebSocket server.
- Claw can be simplified to match the same app pattern used by web-chat and CoinVault.

### What was tricky to build

- The tricky distinction is between deleting legacy dashboard complexity and deleting useful current storage. pi RPC JSON is not old dashboard transport; it is the upstream agent protocol. The per-run output DB is not automatically legacy either, because it contains preset output tables and useful post-run evidence. The cleanup guide therefore targets duplicate transport/UI/API surfaces rather than all JSON or all SQLite.

### What warrants a second pair of eyes

- Review whether `/v1/runs` should be deleted immediately or whether any external operator workflow still depends on it. The guide recommends deletion because the user explicitly rejected backwards compatibility, but this is still the highest-impact API removal.
- Review whether `GET /api/dashboard/sessions/{id}` should be kept as a debug snapshot endpoint or removed in favor of WebSocket hydration only.
- Review the exact frontend API module deletion after checking imports.

### What should be done in the future

- Implement the cleanup in small commits following the guide:
  1. replace `ws_proto.go` with `wstransport.NewServer`;
  2. update snapshot ordinal handling and generated TS transport artifacts;
  3. remove old HTTP UI/routes;
  4. remove `--disable-dashboard`;
  5. clean frontend duplicate modules and raw-frame UX.

### Code review instructions

- Start review with `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.
- Compare Claw's intended `dashboard.Service` wiring to:
  - `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/pinocchio/cmd/web-chat/app/server.go`
  - `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_server.go`
- Validate implementation later with:
  - `buf lint`
  - `buf generate`
  - `go test ./internal/dashboard ./internal/api ./internal/presets`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `devctl up --force --timeout 900s`

### Technical details

Key target import after cleanup:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

Target Claw service wiring:

```go
ws, err := wstransport.NewServer(snapshotProvider{store: s.store})
if err != nil {
    _ = s.Close()
    return nil, err
}
s.ws = ws

hub, err := sessionstream.NewHub(
    sessionstream.WithSchemaRegistry(reg),
    sessionstream.WithHydrationStore(s.store),
    sessionstream.WithUIFanout(ws),
)
```

## Step 4: Upload the sessionstream cleanup guide to reMarkable

After validating the ticket, I uploaded the new cleanup guide as a reMarkable bundle. The bundle includes the cleanup guide and this diary so the review copy contains both the implementation plan and the chronology of why the guide was added.

The uploaded file is `CLAW_SESSIONSTREAM_CLEANUP_GUIDE.pdf` in `/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Publish the cleanup guide to the tablet after storing it in the docmgr ticket.

**Inferred user intent:** The user wants the cleanup plan available for reading/review outside the code editor.

### What I did

- Ran `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`; all checks passed.
- Uploaded the cleanup guide and diary with `remarquee upload bundle`.

### Why

- The user explicitly asked to upload the guide to the tablet.
- Running docmgr validation before upload prevents sending malformed ticket documentation.

### What worked

- The upload succeeded with: `OK: uploaded CLAW_SESSIONSTREAM_CLEANUP_GUIDE.pdf -> /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX`.

### What didn't work

- N/A

### What I learned

- The existing ticket remains docmgr-clean after adding the second design document and new related file links.

### What was tricky to build

- N/A; this step was publishing and validation only.

### What warrants a second pair of eyes

- Review the uploaded guide before implementation, especially the proposal to delete `/v1/runs` and the old embedded polling UI.

### What should be done in the future

- Commit the new guide and diary updates.
- Start implementation with the generic sessionstream transport replacement.

### Code review instructions

- Validate docs with `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.
- Confirm the reMarkable source is `design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md`.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md \
  ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md \
  --name "CLAW SESSIONSTREAM CLEANUP GUIDE" \
  --remote-dir "/ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX" \
  --toc-depth 2 \
  --non-interactive
```

## Step 5: Replace the Claw-local WebSocket adapter with the generic sessionstream transport

The first implementation step removed the now-redundant Claw-local protobuf WebSocket server. The dashboard service now wires `sessionstream/pkg/sessionstream/transport/ws.Server` directly, matching the Pinocchio web-chat and CoinVault pattern documented in the cleanup guide.

This commit also updated HTTP snapshot encoding to use the new `sessionstream.Snapshot.SnapshotOrdinal` field and real `TimelineEntity.CreatedOrdinal` / `TimelineEntity.LastEventOrdinal` values instead of placeholder zeros. That makes the backend compatible with the latest sessionstream API and removes the largest local transport duplication.

### Prompt Context

**User prompt (verbatim):** "go ahead, commit at appropriate intervals, keep a diary"

**Assistant interpretation:** Implement the cleanup plan in focused commits, validate each step, and keep the docmgr diary current.

**Inferred user intent:** The user wants the repository simplified now, not just planned, while preserving reviewable commit boundaries and a clear implementation trail.

**Commit (code):** `ee2a829` — "Use generic sessionstream websocket transport"

### What I did

- Replaced `internal/dashboard.Service.ws` from `*protoWSServer` to `*wstransport.Server`.
- Wired `wstransport.NewServer(snapshotProvider{store: s.store})` in `internal/dashboard/service.go`.
- Deleted `internal/dashboard/ws_proto.go`.
- Deleted `internal/dashboard/ws_proto_test.go`.
- Updated `internal/api/dashboard.go` snapshot encoding from `snap.Ordinal` to `snap.SnapshotOrdinal`.
- Updated REST snapshot entities to use real `CreatedOrdinal` and `LastEventOrdinal` from sessionstream entities.
- Adjusted the WebSocket API smoke test to accept protojson omission of zero-valued ordinals.

### Why

- The updated sessionstream library now owns the generic protobuf WebSocket transport.
- Keeping Claw's local adapter would duplicate transport behavior and create two places to fix generic hydration/fanout bugs.

### What worked

- `go test ./internal/dashboard ./internal/api` passed after the swap and test update.
- The generic transport matched the frontend's protobuf JSON oneof shape.

### What didn't work

- The initial test run failed because `internal/dashboard/ws_proto.go` still referenced `snap.Ordinal`, which no longer exists in the updated sessionstream API.
- After switching to the generic transport, `TestDashboardWebSocketSubscribeSnapshotAndPing` failed because protojson omits zero scalar fields. The test expected explicit string `"0"` for `snapshotOrdinal` and `sinceSnapshotOrdinal`; the generic transport omits those fields when zero.

### What I learned

- The latest sessionstream transport has fully replaced the need for Claw's local adapter.
- Protojson zero-value omission is observable in tests that decode frames into `map[string]any`; generated TypeScript decoders still see default `0n` values.

### What was tricky to build

- The tricky part was not the transport wiring itself; it was aligning tests with generated protobuf JSON semantics. The old adapter manually inserted zero-valued ordinal strings. The generic transport serializes generated protobuf messages, so absent zero fields are correct.

### What warrants a second pair of eyes

- Review whether tests should decode WebSocket frames through generated protobuf Go types instead of raw maps to avoid protojson zero-value assumptions.

### What should be done in the future

- Remove any remaining Claw docs that imply `internal/dashboard/ws_proto.go` is active.

### Code review instructions

- Start in `internal/dashboard/service.go` and verify the service uses `wstransport.NewServer`.
- Confirm `internal/dashboard/ws_proto.go` no longer exists.
- Validate with `go test ./internal/dashboard ./internal/api`.

### Technical details

Target import now used by Claw:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

## Step 6: Remove legacy polling API, legacy inline UI, and dashboard-disabled mode

The second cleanup step removed the old runtime polling API and inline HTML/JS dashboard from the main API server. The server now mounts the dashboard API, dashboard WebSocket, and preset API routes, but no longer serves the old `/v1/runs` polling route family or the inline `/app.js` page.

I also removed the `--disable-dashboard` serve flag and made the dashboard service mandatory at API handler construction time. This matches the cleanup guide's rule: do not preserve a legacy-only runtime server mode when the product direction is the sessionstream dashboard.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Continue the ruthless cleanup plan by removing old compatibility surfaces.

**Inferred user intent:** The user wants future code paths to be unambiguous: dashboard means sessionstream/protobuf, not the old polling UI.

**Commit (code):** `0d1a44f` — "Remove legacy polling API and mandatory dashboard fallback"

**Commit (code):** `d9f82cb` — "Require dashboard API service"

### What I did

- Removed `/v1/runs`, `/v1/runs/{id}`, `/events`, `/messages`, and `/rpc-events` handlers from `internal/api/server.go`.
- Removed old inline `indexHTML` and `appJS` from `internal/api/server.go`.
- Removed `GET /` and `GET /app.js` handler mounting for the old UI.
- Removed `--disable-dashboard` from `internal/commands/root.go`.
- Always construct the dashboard service in `serveHTTP`.
- Wired `api.WithPresetMaterializer(presets.NewMaterializer(...))` in `serveHTTP` so preset routes remain functional after cleanup.
- Added a handler-construction invariant that `api.Server` requires both runtime and dashboard services.
- Removed per-handler dashboard-not-configured fallback branches.

### Why

- The old UI and route family supported the pre-sessionstream polling model.
- Leaving them mounted would keep two dashboard models alive and increase future maintenance cost.
- `--disable-dashboard` only existed to support that legacy-only mode.

### What worked

- `go test ./internal/api ./internal/commands` passed after the route and CLI cleanup.
- `go test ./...` later passed with the cleanup included.

### What didn't work

- The cleanup was split into two commits because the first pass removed the legacy routes and flag but still left handler-level dashboard-not-configured fallbacks. I followed up by making the dashboard service mandatory.

### What I learned

- `serveHTTP` needed explicit preset materializer wiring; otherwise the cleanup would leave preset routes dependent on fallback materializer behavior rather than the configured runs directory.

### What was tricky to build

- The tricky part was deciding where to enforce the mandatory dashboard invariant. I used `Server.Handler()` to panic if `runtime` or `dashboard` is missing. This keeps the existing option-style constructor but prevents silently serving a half-configured API.

### What warrants a second pair of eyes

- Review whether the API constructor should be refactored further to return `(*Server, error)` instead of panicking from `Handler()` when required services are absent.
- Confirm no external script still relies on `/v1/runs`.

### What should be done in the future

- If the Go backend should serve the built React app in production, add a dedicated embedded static handler rather than reviving the inline polling UI.

### Code review instructions

- Review `internal/api/server.go` to confirm only current dashboard/preset routes are mounted.
- Review `internal/commands/root.go` to confirm `--disable-dashboard` is gone and dashboard construction is unconditional.
- Validate with `go test ./...`.

### Technical details

Removed legacy route family:

```text
POST /v1/runs
GET  /v1/runs
GET  /v1/runs/{id}
GET  /v1/runs/{id}/events
GET  /v1/runs/{id}/messages
GET  /v1/runs/{id}/rpc-events
```

## Step 7: Remove the unused frontend dashboard API wrapper

After the backend cleanup, I removed a stale frontend API wrapper that was not imported by the active app. The canonical frontend REST path is the RTK Query service under `web/src/services/dashboardApi.ts`.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Continue deleting unused compatibility/duplicate frontend code.

**Inferred user intent:** The user wants one obvious frontend API path, not parallel wrappers.

**Commit (code):** `40086c2` — "Remove unused dashboard API wrapper"

### What I did

- Deleted `web/src/api/dashboardApi.ts`.
- Removed empty `web/src/api/` directory.
- Verified no imports referenced the deleted wrapper.
- Ran `cd web && pnpm typecheck`.

### Why

- The active app imports `web/src/services/dashboardApi.ts` for RTK Query.
- Keeping an unused imperative fetch wrapper creates confusion about the supported frontend API layer.

### What worked

- TypeScript typecheck passed after deletion.

### What didn't work

- N/A

### What I learned

- The duplicate wrapper was entirely unused and safe to remove.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- Keep new REST calls in `web/src/services/dashboardApi.ts` unless there is a deliberate architecture change.

### Code review instructions

- Confirm no imports of `@/api/dashboardApi` remain.
- Validate with `cd web && pnpm typecheck`.

### Technical details

Search used:

```bash
rg "@/api/dashboardApi|src/api/dashboardApi|fetchSnapshot\(|startSession\(|stopSession\(|abortSession\(" web/src
```

## Step 8: Preserve sessionstream ordinals through the frontend and sort timeline globally

The next implementation step fixed the main ordering bug. The frontend no longer derives selected-run timeline entities by fixed kind buckets. It now preserves `createdOrdinal` / `lastEventOrdinal` from snapshot entities and stamps live UI events with `eventOrdinal`, then sorts all selected-run entities by ordinal/time.

This makes thinking, tool calls, tool results, bash execution, messages, and raw fallback frames interleave according to sessionstream order instead of by entity kind.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Implement the timeline ordering part of the visual/sessionstream cleanup.

**Inferred user intent:** The user wants the dashboard transcript to read in the same order the agent actually executed work.

**Commit (code):** `f730a9e` — "Order dashboard timeline by sessionstream ordinals"

### What I did

- Added `firstOrdinal`, `lastOrdinal`, and `sortTimeMs` to frontend `TimelineEntity`.
- Updated `web/src/ws/snapshotMapping.ts` to preserve `SnapshotEntity.createdOrdinal` and `lastEventOrdinal`.
- Updated `web/src/ws/wsManager.ts` to stamp live UI event entities with `eventOrdinal`.
- Updated `web/src/store/dashboardSlice.ts` to preserve an entity's first ordinal across later upserts.
- Replaced fixed kind-order timeline derivation in `web/src/App.tsx` with a global selected-run collection and sort.
- Updated WebSocket mapping tests for ordinal metadata.

### Why

- The previous `RENDER_ORDER` loop grouped all thinking before all messages before all tool calls, which destroyed the transcript order.
- Tool result updates should update the same card without moving the card from its original call position.

### What worked

- `cd web && pnpm typecheck` passed.
- `cd web && pnpm test -- src/ws` passed after updating expected mapped entity shape.

### What didn't work

- The first test run failed because mapping tests expected exact entity objects without the newly added metadata fields.

### What I learned

- The updated sessionstream snapshot transport gives the frontend enough ordering metadata to fix hydrated timeline order, not just live event order.

### What was tricky to build

- The key invariant is that `firstOrdinal` must be stable. Later tool or message updates should change content and `lastOrdinal`, but should not move the card to the end of the transcript.

### What warrants a second pair of eyes

- Review the fallback ordering rules in `compareTimelineEntities`, especially behavior when one entity has an ordinal and another only has a timestamp.

### What should be done in the future

- Add a dedicated Redux selector test for thinking → tool → message ordering.

### Code review instructions

- Review `web/src/App.tsx`, `web/src/store/dashboardSlice.ts`, and `web/src/ws/snapshotMapping.ts` first.
- Validate with `cd web && pnpm test -- src/ws`.

### Technical details

Primary sort order:

```text
firstOrdinal or lastOrdinal
then sortTimeMs
then kind tie-break only as a final fallback
```

## Step 9: Polish timeline rendering, code readability, tool arguments, raw-frame UX, and layout

The final implementation step in this batch addressed the most visible timeline issues: thinking is markdown-rendered and expanded by default, tool cards show arguments and results clearly, code blocks no longer use underline styling, timestamps are added where entity payloads expose time fields, and the debug pane now participates in layout instead of overlaying the main timeline.

The backend RPC mapper now also reads real pi `tool_execution_start.args` objects, which were present in the inventory reorder run. Without that change the frontend could not show tool call arguments even if the card UI supported them.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Implement the visual fixes that can be completed without adding new protobuf fields.

**Inferred user intent:** The user wants the dashboard to become a readable transcript, not just a raw stream of loosely grouped cards.

**Commit (code):** `5202fd2` — "Polish dashboard timeline rendering"

### What I did

- Updated `internal/dashboard/frame_mapper.go` to read tool call `args` and `partialResult` fields.
- Added `TestMapRPCFrameToolStartUsesArgsObject`.
- Changed `ThinkingCard` to default expanded and render markdown via `MarkdownRenderer`.
- Added date/time rendering support to `Timestamp` and used it in message, tool, bash, and raw-frame headers where timestamps exist.
- Renamed the raw-frame toggle to `Developer: show unmapped RPC frames` / `Hide unmapped RPC frames`.
- Changed `ToolCard` labels from `Input` to `Arguments` and formatted tool result content arrays as readable text.
- Updated code block CSS to remove underline styling and improve line height/max-width behavior.
- Added `web/src/App.css` grid layout so the debug pane takes space instead of overlaying the timeline.
- Updated `DebugPane` CSS from fixed positioning to normal layout participation.
- Added `min-width: 0` to dashboard layout containers to allow long code blocks to shrink/scroll within available space.

### Why

- The real inventory reorder RPC frames used `args`, so the mapper had to preserve that field before the UI could display it.
- Thinking often contains markdown-like structure and should not be hidden by default.
- The debug pane overlap was caused by fixed positioning; the main app layout needed to reserve space for it.

### What worked

- `go test ./internal/dashboard ./internal/api` passed.
- `cd web && pnpm typecheck` passed.
- `cd web && pnpm test -- src/ws` passed.
- Full validation later passed with `go test ./...`, `pnpm typecheck`, `pnpm test -- src/ws`, and `pnpm build`.

### What didn't work

- Full “date/time in every header” is only complete for entity types that already carry timestamp fields. `ClawThinkingEntity` currently lacks a timestamp field, so thinking headers still need either protobuf schema support or a frontend wrapper-level timestamp to show a real time.

### What I learned

- Some visual issues were actually data mapping issues. Tool arguments could not be fixed only in React because the Go mapper was discarding the real `args` object.
- Layout overlap required both changing the debug pane positioning and ensuring parent grid/flex children have `min-width: 0`.

### What was tricky to build

- The tool result shape can be raw text, JSON, or an RPC content array. `ToolCard` now extracts text blocks from `{content:[{type:"text", text:"..."}]}` but falls back to pretty JSON for other shapes.

### What warrants a second pair of eyes

- Review `formatToolResult` to ensure it does not hide useful non-text result blocks.
- Review the CSS changes in a real browser with long SQL output and the debug pane open.
- Decide whether to add timestamp fields to `ClawThinkingEntity` so thinking headers can show date/time too.

### What should be done in the future

- Add Storybook fixtures for long code, markdown thinking, and interleaved timelines.
- Add a real browser smoke test against `inventory-reorder-v1` or a replay fixture.

### Code review instructions

- Review `internal/dashboard/frame_mapper.go` for `args` parsing.
- Review `ThinkingCard`, `ToolCard`, `CollapsibleCode.css`, `App.css`, and `DebugPane.css` for visible behavior.
- Validate with:
  - `go test ./...`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `cd web && pnpm build`

### Technical details

Validation completed:

```bash
go test ./...
cd web && pnpm typecheck
cd web && pnpm test -- src/ws
cd web && pnpm build
```

Vite still reports the pre-existing warnings about `outDir ../static/dist` being outside the web project root and the large bundle chunk.

## Step 10: Add thinking timestamps to protobuf entities

This step closed the remaining timestamp gap from the previous rendering pass. Message, tool, bash, raw-frame, and run cards already had usable timestamps, but thinking entities did not carry timestamp fields in the dashboard protobuf schema. I added `created_at_ms` and `updated_at_ms` to `ClawThinkingEntity`, regenerated Go and TypeScript protobuf bindings, and updated the projector/frontend mapper/card to carry and render those values.

The result is that thinking blocks now behave like message blocks from a transcript perspective: they can be ordered by sessionstream ordinals, rendered as markdown, left expanded by default, and labeled with a real date/time in the header.

### Prompt Context

**User prompt (verbatim):** "go ahead."

**Assistant interpretation:** Continue from the prior implementation summary and complete the remaining known TODOs: thinking timestamps, Storybook/replay fixtures, and browser smoke validation.

**Inferred user intent:** The user wants the cleanup/timeline ticket finished rather than stopping after the initial cleanup batch.

**Commit (code):** `2549512` — "Add thinking timestamps to dashboard entities"

### What I did

- Added `created_at_ms` and `updated_at_ms` fields to `proto/claw/dashboard/v1/dashboard.proto` `ClawThinkingEntity`.
- Ran `buf generate` to update:
  - `internal/pb/proto/claw/dashboard/v1/dashboard.pb.go`
  - `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts`
- Updated `internal/dashboard/projector.go` to set thinking `CreatedAtMs`/`UpdatedAtMs` on delta and finished events.
- Updated frontend view type `ClawThinkingEntity` with `createdAtMs` and `updatedAtMs`.
- Updated `web/src/ws/snapshotMapping.ts` to map generated thinking timestamp fields into view payloads.
- Updated `ThinkingCard` to render a date/time timestamp in the header.
- Updated MSW fixtures with thinking timestamps.

### Why

- The user explicitly asked for date/time in individual block headers.
- Thinking blocks were the one timeline card type that lacked timestamp data at the entity schema level.

### What worked

- `go test ./internal/dashboard` passed.
- `cd web && pnpm typecheck` passed.
- `cd web && pnpm test -- src/ws` passed.

### What didn't work

- N/A

### What I learned

- Adding the timestamp at the protobuf entity level is cleaner than inventing a frontend-only timestamp because snapshots, live events, Redux state, and component props all receive the same durable value.

### What was tricky to build

- The timestamp is a projected entity concern, not an RPC frame concern. The incoming thinking delta does not need to carry time; the projector can assign `now` consistently, as it already does for message and raw-frame entities.

### What warrants a second pair of eyes

- Review protobuf field numbering and confirm adding fields 6 and 7 is acceptable for current generated clients.

### What should be done in the future

- If thinking segments are later split into multiple subsegments, revisit whether timestamps belong per segment or per aggregate thinking entity.

### Code review instructions

- Review `proto/claw/dashboard/v1/dashboard.proto` and `internal/dashboard/projector.go` first.
- Validate with `buf generate`, `go test ./internal/dashboard`, and `cd web && pnpm typecheck`.

### Technical details

New proto fields:

```protobuf
message ClawThinkingEntity {
  string message_id = 1;
  string run_id = 2;
  string text = 3;
  bool streaming = 4;
  string parent_message_id = 5;
  int64 created_at_ms = 6;
  int64 updated_at_ms = 7;
}
```

## Step 11: Add Storybook fixtures for markdown thinking, tool args/results, and interleaved timelines

This step added visual fixtures for the main timeline UX cases so future frontend work has durable examples. The new stories cover markdown-rendered thinking, bash tool arguments with extracted text results, and an interleaved thinking → tool → thinking → message transcript.

These stories do not replace browser smoke testing, but they make the problematic states easy to inspect without launching a live agent or depending on the inventory reorder run artifacts.

### Prompt Context

**User prompt (verbatim):** (same as Step 10)

**Assistant interpretation:** Add the Storybook/replay-style visual fixtures that were still listed as TODOs.

**Inferred user intent:** The user wants visible regression examples for the issues they reported.

**Commit (code):** `4302739` — "Add timeline UX Storybook fixtures"

### What I did

- Updated `ThinkingCard.stories.tsx`:
  - renamed the default story to `DefaultExpanded`;
  - kept an explicit `Collapsed` story;
  - added a `Markdown` story with bullets and fenced SQL.
- Updated `ToolCard.stories.tsx`:
  - added `BashArgumentsAndResult` showing JSON `args` and RPC content-array result extraction.
- Updated `Timeline.stories.tsx`:
  - added `firstOrdinal`/`lastOrdinal` metadata to fixtures;
  - added `InterleavedThinkingToolAndMessage` with thinking, tool call, second thinking block, and final message.
- Ran `cd web && pnpm typecheck`.
- Ran `cd web && pnpm build-storybook`.

### Why

- The user-visible bugs were visual/transcript issues, so Storybook examples are useful for review and future regression checks.
- Interleaving is easier to reason about with a small deterministic fixture than with a thousand-frame live run.

### What worked

- Typecheck passed.
- Storybook build passed.

### What didn't work

- Storybook still emits the pre-existing warning about `eval` in Storybook preview runtime.
- Storybook build still emits large chunk warnings.

### What I learned

- The Timeline organism itself renders the order it receives; ordering is owned by `App.tsx`/selectors. Storybook fixtures therefore sort the sample array by ordinals to demonstrate the intended final render order.

### What was tricky to build

- The stories need to show the exact problematic combinations without importing live WebSocket state. That means the fixture must include both entity payloads and ordering metadata.

### What warrants a second pair of eyes

- Review whether a dedicated replay harness should supplement these Storybook examples for automated end-to-end timeline validation.

### What should be done in the future

- Add a Redux selector/unit test for interleaving once timeline selection is extracted from `App.tsx`.

### Code review instructions

- Review the three changed story files.
- Run `cd web && pnpm build-storybook`.

### Technical details

Validation:

```bash
cd web && pnpm typecheck
cd web && pnpm build-storybook
```

## Step 12: Run full validation and browser smoke against the inventory reorder run

The final step in this batch restarted the fullstack app through `devctl`, opened the Vite frontend, and selected the existing `inventory-reorder-v1-20260514T194913.819471434` run. The dashboard hydrated from sessionstream and rendered the real inventory timeline with interleaved thinking/tool/message cards, visible tool results, developer raw-frame wording, and the debug pane in a non-overlapping layout column.

This validates the cleanup path end-to-end at the UI level without launching a new live agent run. The existing inventory reorder run is the user-provided evidence case and exercises the relevant frame mix: thinking deltas, tool starts, tool updates/results, final messages, and a large amount of RPC activity.

### Prompt Context

**User prompt (verbatim):** (same as Step 10)

**Assistant interpretation:** Complete final validation, including browser smoke against the real example run.

**Inferred user intent:** The user wants confidence that the cleanup and visual changes work in the running dashboard, not only in unit tests.

### What I did

- Ran `CLAW_DEVCTL_DOCKER_BUILD=0 devctl up --force --timeout 900s`.
- Opened `http://127.0.0.1:5173` with Playwright.
- Confirmed scenario catalog loaded.
- Confirmed WebSocket status reached `hydrated`.
- Selected the existing inventory reorder run.
- Confirmed the run timeline rendered with:
  - run header;
  - thinking blocks;
  - tool result cards;
  - final assistant message;
  - developer raw-frame toggle text;
  - debug pane as a right-side layout column rather than overlaying the timeline.
- Ran full validation commands after the smoke test.

### Why

- The browser smoke directly exercises the real user-provided run and the latest generic sessionstream transport.
- It also checks layout behavior that unit tests cannot see.

### What worked

- `devctl up` completed successfully and started backend/frontend services.
- Browser loaded the app at `http://127.0.0.1:5173`.
- The dashboard hydrated both the aggregate dashboard session and the selected inventory run session.
- The real inventory run timeline rendered after selecting the sidebar run.
- Full validation passed:
  - `go test ./...`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `cd web && pnpm build`

### What didn't work

- Browser console still showed known non-blocking issues:
  - `WebSocket connection to 'ws://127.0.0.1:5173/api/dashboard/ws' failed: WebSocket is closed before the connection is established.`
  - `Failed to load resource: the server responded with a status of 404 (Not Found) @ /favicon.ico`
- `pnpm build` still showed the pre-existing Vite warnings:
  - `outDir .../static/dist is not inside project root and will not be emptied`
  - large chunk warning.

### What I learned

- The generic sessionstream transport hydrates the existing run correctly.
- The debug pane layout no longer hides the main timeline in the tested viewport.
- The real inventory run is still a useful smoke fixture because it has many interleaved RPC events and large SQL/tool outputs.

### What was tricky to build

- The browser smoke selected an already-existing run rather than launching a new live agent. This avoids LLM/API variability while still validating the rendering and hydration path for the user-provided problematic run.

### What warrants a second pair of eyes

- Review visual spacing and labels in the actual browser; the accessibility snapshot confirms content and layout structure, but a human should judge density and readability.
- Investigate the initial WebSocket close warning if it appears after a clean browser/session startup; it may be a React StrictMode/dev-server reconnect artifact.

### What should be done in the future

- Add a favicon or suppress the favicon 404.
- Consider code splitting to address Vite's large chunk warning.
- Add automated browser assertions for selected-run timeline ordering.

### Code review instructions

- Start dev stack with `CLAW_DEVCTL_DOCKER_BUILD=0 devctl up --force --timeout 900s`.
- Open `http://127.0.0.1:5173`.
- Select `inventory-reorder-v1-20260514T194913.819471434` from the run list.
- Confirm the timeline is readable and the debug pane does not overlap the main timeline.

### Technical details

Validation commands:

```bash
go test ./...
cd web && pnpm typecheck
cd web && pnpm test -- src/ws
cd web && pnpm build
```

## Step 13: Design timeline debuggability and export observability pass

The latest browser review showed that the timeline is improved but still not understandable enough: tool calls are visually too subtle, tool results do not clearly explain what command produced them, and weird formatting makes it hard to distinguish agent prose from tool stdout. Rather than patching one card in isolation, I wrote a new intern-facing implementation guide for the next pass: visible entity IDs, stronger tool call/result pairing, frontend stream recording, backend artifact exports, and full debug ZIP bundles.

This step intentionally produced design/documentation rather than production code. The goal was to turn the user’s screenshot feedback into a clear technical plan with file references, API shapes, data contracts, implementation order, tests, and CoinVault/web-chat observability references.

### Prompt Context

**User prompt (verbatim):** "Ok so it's still not great, it's better but not perfect. For example, I don't really understand the tool results / don't see to have tool calls. /tmp/pi-clipboard-115c4a9a-8c37-4667-b3b7-f639d9184a62.png 

There's also some weird formatting: /tmp/pi-clipboard-6f8965f8-91a9-4d2b-9b0d-5698a649f338.png


Maybe it would be useful to show timeline entity ids, and also a download button to get a yaml/json export of the timeline, but also of the session jsonl, and also whatever else we have in the sqlite / the sqlite dbs themselves too. And also a ZIP with everything, that way we can debug things. Also allow downloading / tracking events in the frontend. I think we have full end to end observability / debugging in coinvault / web-chat. so maybe there is something to be found there.

Create a new design / implementation guide in the ticket.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Analyze the screenshot feedback, compare Claw’s current timeline/debug path with CoinVault/web-chat observability, and create a detailed implementation guide in the existing docmgr ticket, then upload it to reMarkable.

**Inferred user intent:** The user wants the next implementation pass scoped clearly before more coding: better tool-call readability and a complete debug/export evidence path for future troubleshooting.

### What I did

- Created `design/03-timeline-debuggability-and-export-implementation-guide.md` in the `CLAW-DASHBOARD-TIMELINE-UX` ticket.
- Analyzed the two supplied screenshots with a vision model and folded the findings into the guide.
- Reviewed current Claw files for tool rendering, timeline switching, WebSocket debug frames, dashboard API, dashboard service, and projection/mapping.
- Reviewed CoinVault/web-chat reference files for export actions, stream debug recording, debug routes, and reconciliation SQLite patterns.
- Added new unchecked implementation tasks for entity IDs, ToolCard redesign, frontend stream debug, backend exports, and export menu validation.
- Related the new design document to the most important Claw and CoinVault files.

### Why

- The remaining issue is not just formatting; it is missing observability and traceability from visible UI card to raw event evidence.
- CoinVault/web-chat already solved several adjacent problems, so the Claw guide should reuse those proven patterns without importing chat-specific concepts.

### What worked

- The guide now gives an intern a clear map of the system and a commit-by-commit implementation sequence.
- The design includes concrete API routes, ZIP layout, frontend recorder pseudocode, backend export pseudocode, security constraints, and tests.

### What didn't work

- N/A for implementation, because this step was documentation-only.

### What I learned

- Claw currently has small Redux debug-frame summaries, while CoinVault has a richer in-memory frontend stream recorder plus backend debug/reconcile export routes.
- Passing only `payload` into timeline cards hides the wrapper metadata (`kind`, `id`, `firstOrdinal`, `lastOrdinal`) that the UI now needs for debugging.

### What was tricky to build

- The guide had to separate three related but distinct concerns: readable tool result UX, stable timeline/entity identity, and downloadable debug evidence. Treating them as one observability design keeps the implementation coherent.

### What warrants a second pair of eyes

- Review the proposed backend export route names and artifact enum before implementation.
- Review whether YAML export should add a dependency or be deferred behind JSON/JSONL.
- Review safe artifact resolution from run entity paths to avoid path traversal.

### What should be done in the future

- Implement the newly added Phase 12–16 tasks in focused commits.
- Add browser smoke tests or Playwright assertions around downloaded artifacts once the export API exists.

### Code review instructions

- Start with `design/03-timeline-debuggability-and-export-implementation-guide.md`.
- Cross-check the CoinVault references listed in the guide before implementing the frontend stream recorder or backend debug SQLite.
- Validate docs with `docmgr doctor --ticket CLAW-DASHBOARD-TIMELINE-UX --stale-after 30`.

### Technical details

The new guide proposes these endpoint families:

```text
GET /api/dashboard/sessions/{id}/export/timeline?format=json|yaml&download=true
GET /api/dashboard/sessions/{id}/export/session-jsonl
GET /api/dashboard/sessions/{id}/export/rpc-events?format=json|jsonl|sqlite
GET /api/dashboard/sessions/{id}/export/artifact/{name}
GET /api/dashboard/sessions/{id}/export/bundle.zip
POST /api/dashboard/sessions/{id}/debug/frontend/upload
```

## Step 14: Show timeline entity IDs, ordinals, and correlation IDs

This step implemented the first debuggability phase from the new guide. The timeline can now expose the wrapper metadata that was already present in Redux but hidden from the UI: entity kind, entity ID, sessionstream ordinal range, run ID, message/thinking/frame IDs, and tool call ID.

The key design choice was to render metadata at the timeline wrapper level rather than bolting it into every card payload. The wrapper owns `kind`, `id`, `firstOrdinal`, and `lastOrdinal`, so it is the correct place to render traceability metadata consistently across messages, thinking blocks, tool calls, bash executions, and raw frames.

### Prompt Context

**User prompt (verbatim):** "Ok, add tasks and phases to the ticket, then implement them one by one, keeping a detailed diary, and committing at appropriate times"

**Assistant interpretation:** Continue from the debug/export design guide, make the ticket tasks actionable, then implement each phase with focused commits and diary updates.

**Inferred user intent:** The user wants the design guide turned into production changes incrementally while preserving reviewable documentation and git history.

**Commit (code):** `835aaa9` — "Show timeline entity debug identifiers"

### What I did

- Added `showEntityIds` to the dashboard Redux state.
- Added a `toggleEntityIds` reducer/action.
- Wired `showEntityIds` through `App.tsx` into `DashboardShell` and `Timeline`.
- Added a developer toggle labeled `Developer: show timeline entity IDs` next to the raw-frame toggle.
- Updated `Timeline.tsx` to render a metadata strip under each visible timeline card when enabled.
- The metadata strip shows:
  - `kind/id`;
  - ordinal range;
  - run ID;
  - tool call ID for tool cards;
  - message/thinking/frame IDs where available.
- Added a `Copy ID` button that copies the combined debug label.
- Ran `cd web && pnpm typecheck`.

### Why

- The user specifically asked for timeline entity IDs to make debugging easier.
- The current UI made it impossible to point to a specific broken card without a screenshot.

### What worked

- TypeScript typecheck passed.
- The change was frontend-only and did not require protobuf or backend changes because the wrapper metadata was already available.

### What didn't work

- N/A

### What I learned

- Passing only card payloads hides exactly the metadata needed for observability. The timeline wrapper has to remain visible in the component model even when the visual card primarily renders payload content.

### What was tricky to build

- The implementation had to keep normal users out of developer noise while still making IDs easy to reveal. A global developer toggle is a reasonable first step; a future iteration can add hover-only or per-card debug disclosures.

### What warrants a second pair of eyes

- Review whether `showEntityIds` should persist in localStorage like the planned frontend stream debug toggle.
- Review if `Copy ID` should copy only the stable entity identifier or the full debug label.

### What should be done in the future

- Add entity ID display to Storybook fixtures.
- Add deeplinks/anchors for timeline entities once routing or URL state exists.

### Code review instructions

- Start with `web/src/components/organisms/Timeline/Timeline.tsx` and `Timeline.css`.
- Then review Redux wiring in `web/src/store/dashboardSlice.ts`, `web/src/App.tsx`, and `DashboardShell.tsx`.
- Validate with `cd web && pnpm typecheck`.

### Technical details

The metadata strip is intentionally derived from `TimelineEntity`, not protobuf payloads alone:

```ts
entity.kind
entity.id
entity.firstOrdinal
entity.lastOrdinal
entity.payload.runId
entity.payload.toolCallId
```

## Step 15: Redesign ToolCard around command preview and structured results

This step addressed the user's main complaint: tool calls technically existed, but the UI did not make them legible as tool calls. The card now says `Tool call`, shows the tool name and call ID, pulls bash command previews out of JSON arguments, summarizes result type/line count/byte count, and separates result text from raw result JSON.

The implementation also moved parsing out of the React component into a small tested parser module. That keeps the UI readable and gives us a place to keep improving result detection for MCP content arrays, process-style stdout/stderr/exit-code payloads, JSON payloads, and plain text.

### Prompt Context

**User prompt (verbatim):** (same as Step 14)

**Assistant interpretation:** Continue implementing the phases one by one; Phase 13 is the ToolCard redesign described by the new guide.

**Inferred user intent:** The user wants tool calls/results to be understandable without opening raw frames or reading ambiguous code blocks.

**Commit (code):** `ad2a161` — "Clarify tool call result rendering"

### What I did

- Rewrote `ToolCard.tsx` to render:
  - a stronger `Tool call` header;
  - tool name and status pill;
  - command/argument summary;
  - `call_id`;
  - start/end timestamps and duration;
  - summary metrics for argument capture, result type, line count, byte count, and exit code;
  - command preview for bash-style calls;
  - collapsible `Arguments JSON`;
  - `Result text` and optional `stdout`/`stderr` sections;
  - collapsible `Raw result JSON` when the parsed result differs from display text.
- Added `toolParsing.ts` with:
  - `parseToolArguments`;
  - `parseToolResult`;
  - MCP content-array detection;
  - process-result stdout/stderr/exit-code detection;
  - JSON/plain-text fallback behavior.
- Added `toolParsing.test.ts` for the parser behavior.
- Reworked `ToolCard.css` for a more prominent macOS1-style card.
- Ran:
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- ToolCard`

### Why

- The previous card showed `Result` but did not teach the reader what tool call produced it.
- Tool output should be monospace/structured, while raw JSON should be available but not the primary reading path.

### What worked

- Typecheck passed.
- ToolCard/parser tests passed after fixing the invalid JSON test fixture.

### What didn't work

- The first parser test used a manually escaped JSON string that was invalid. The failure was:
  - `expected undefined to be 'sqlite3 /data/input.db ".schema"'`
- I fixed it by constructing the test input with `JSON.stringify(...)` instead of hand-escaping nested quotes.

### What I learned

- Tool call readability depends on the argument parser as much as the result parser. Showing the command preview in the header changes the card from “random result block” into “this command produced this output.”

### What was tricky to build

- MCP content-array results and process stdout/stderr results are different shapes, but both should produce a simple default `Result text` for readers. The parser returns a view model so the UI can render the same card structure across shapes.

### What warrants a second pair of eyes

- Review whether the parser should recognize more pi-specific fields beyond `content`, `stdout`, `stderr`, and `exit_code`.
- Review if the summary grid is too visually dense for very narrow screens.

### What should be done in the future

- Add table detection for ASCII/pipe/CSV output.
- Add copy buttons per command/result section.
- Add a full-width output viewer for large SQL results.

### Code review instructions

- Start with `web/src/components/molecules/ToolCard/toolParsing.ts` and tests.
- Then review `ToolCard.tsx` for the resulting view model rendering.
- Validate with `cd web && pnpm typecheck && pnpm test -- ToolCard`.

### Technical details

The parser currently recognizes:

```ts
{ content: [{ type: 'text', text: '...' }] }
{ stdout: '...', stderr: '...', exit_code: 0 }
plain text
arbitrary JSON
```

## Step 16: Add frontend stream debug recording and JSON download

This step added the frontend half of end-to-end observability. The dashboard can now record WebSocket lifecycle events, raw WebSocket messages, parsed server frames, snapshots, and UI event entity mappings into an in-memory debug log that is gated by a developer toggle.

The implementation mirrors the CoinVault/web-chat pattern but uses Claw-specific names and export schema. It does not put raw traffic in Redux; Redux still holds app state and a small visible debug summary. The full stream recorder lives outside Redux, is opt-in, and can be downloaded as JSON for bug reports.

### Prompt Context

**User prompt (verbatim):** (same as Step 14)

**Assistant interpretation:** Implement Phase 14 from the ticket: frontend stream debug recording and downloadable frontend event exports.

**Inferred user intent:** The user wants debugging evidence from the browser, not just backend snapshots, so UI mapping bugs can be diagnosed after the fact.

**Commit (code):** `dbe8939` — "Record frontend stream debug events"

### What I did

- Added `web/src/ws/streamDebug.ts` with:
  - opt-in localStorage/memory toggle;
  - bounded in-memory debug entries;
  - lifecycle/raw/parsed/snapshot/UI-event record helpers;
  - `frontendDebugExport()`;
  - `downloadFrontendDebugJSON()`;
  - `window.__clawStreamDebug` console hook.
- Added `web/src/ws/streamDebug.test.ts`.
- Wired `wsManager.ts` to record:
  - connect/open/close/error lifecycle;
  - raw WebSocket messages;
  - parsed debug frames;
  - snapshot entity mappings;
  - UI event entity mappings.
- Added developer controls in `DashboardShell`:
  - enable/disable frontend stream recording;
  - download frontend events JSON;
  - clear frontend events.
- Ran:
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- streamDebug`

### Why

- The user explicitly asked to allow downloading/tracking events in the frontend.
- Browser-side recording is necessary to debug decode/mapping/rendering drift that backend exports cannot see.

### What worked

- Typecheck passed.
- Stream debug tests passed.
- Existing WebSocket mapping/protobuf tests also ran and passed under the filtered Vitest invocation.

### What didn't work

- The visible event count updates when the user toggles/downloads/clears, not continuously as frames arrive. This is acceptable for the first implementation but can be improved with a subscription mechanism later.

### What I learned

- Claw already had small `debugEvents` in Redux for the debug pane, but that is intentionally truncated and unsuitable as a full evidence export. A separate opt-in recorder is the right boundary.

### What was tricky to build

- The recorder must work in tests where `window.localStorage` may not exist, while still using localStorage in the browser so the toggle survives refreshes. The implementation uses a memory fallback and guards browser-only APIs.

### What warrants a second pair of eyes

- Review whether raw WebSocket payload capture should have a stricter maximum byte cap per frame.
- Review whether frontend stream recording controls belong in the main timeline controls temporarily or should move into a dedicated export menu after Phase 16.

### What should be done in the future

- Add backend upload to build a reconciliation SQLite from frontend records.
- Include frontend debug JSON/SQLite in the full run ZIP.

### Code review instructions

- Start with `web/src/ws/streamDebug.ts`.
- Then inspect the `wsManager.ts` record call sites.
- Validate with `cd web && pnpm typecheck && pnpm test -- streamDebug`.

### Technical details

The frontend JSON export schema starts with:

```json
{
  "schemaVersion": "claw.frontendDebug.v1",
  "runId": "...",
  "exportedAt": "...",
  "entries": []
}
```

## Step 17: Add backend dashboard run export endpoints

This step added the backend export surface for run debugging. The API can now export timeline snapshots as JSON/YAML, serve inferred run artifacts such as input/output SQLite databases and prompt/preset files, export `rpc_events` from the output database, and produce a ZIP bundle with a manifest and all available evidence.

The implementation deliberately uses enum-style artifact names instead of arbitrary file paths. Artifact resolution starts from the projected run entity and known preset-run sibling files, which is safer and makes the export behavior easier to review.

### Prompt Context

**User prompt (verbatim):** (same as Step 14)

**Assistant interpretation:** Implement Phase 15 from the ticket: backend exports for timeline, session JSONL, runtime/RPC data, SQLite artifacts, and a full ZIP bundle.

**Inferred user intent:** The user wants one-click backend evidence for debugging confusing timeline rendering and agent execution outcomes.

**Commit (code):** `9b618fb` — "Add dashboard run export endpoints"

### What I did

- Added `internal/api/dashboard_exports.go`.
- Mounted export routes in `internal/api/server.go`:
  - `GET /api/dashboard/sessions/{id}/export/timeline?format=json|yaml&download=true`
  - `GET /api/dashboard/sessions/{id}/export/session-jsonl`
  - `GET /api/dashboard/sessions/{id}/export/rpc-events?format=json|jsonl&download=true`
  - `GET /api/dashboard/sessions/{id}/export/artifact/{name}`
  - `GET /api/dashboard/sessions/{id}/export/bundle.zip`
- Added timeline export structures with entity kind, ID, created/last ordinals, payload type, and protojson payload.
- Added safe artifact resolution for:
  - `input-db`
  - `output-db`
  - `session-jsonl`
  - `prompt`
  - `preset-json`
  - `hydration-db`
- Added output DB `rpc_events` export as JSON or JSONL.
- Added ZIP bundle generation with:
  - `manifest.json`
  - `README.md`
  - timeline JSON/YAML/entities JSONL
  - session JSONL when available
  - input/output DBs when available
  - prompt/preset artifacts when available
  - dashboard hydration DB when configured by path
  - RPC events when available
- Added `dashboard.Service.SQLitePath()` so export code can include the hydration DB when the dashboard was configured with `WithSQLitePath`.
- Ran:
  - `gofmt`
  - `go test ./internal/api ./internal/dashboard`
  - `go test ./...`

### Why

- The user explicitly requested JSON/YAML timeline export, session JSONL, SQLite DB downloads, and a full ZIP with everything useful for debugging.
- Backend exports are needed before the frontend export menu can link to real artifacts.

### What worked

- All Go tests passed.
- The endpoint implementation compiles across the full repo.

### What didn't work

- I initially assumed `ClawRunEntity` exposed `SessionPath`. It does not. The compile error was:
  - `internal/api/dashboard_exports.go:227:64: run.SessionPath undefined (type *dashboardv1.ClawRunEntity has no field or method SessionPath)`
- I fixed this by inferring `session.jsonl`, `prompt.md`, and `preset.json` from the output DB directory for preset runs.

### What I learned

- `ClawRunEntity` has input/output DB paths and prompt but not the session JSONL path. For preset runs, sibling inference is practical; for manually created runs, a future protobuf field may be cleaner.

### What was tricky to build

- The export surface needs to be useful without becoming an arbitrary file downloader. Restricting downloads to named artifacts and resolving them from run metadata preserves a safer boundary.

### What warrants a second pair of eyes

- Review artifact resolution and path safety.
- Review whether `ClawRunEntity` should grow an explicit `session_path` field instead of relying on sibling inference.
- Review whether ZIP generation should stream instead of buffering if run artifacts become large.

### What should be done in the future

- Add backend unit tests for each export endpoint and ZIP manifest contents.
- Add frontend upload/reconciliation SQLite endpoint for frontend debug records.

### Code review instructions

- Start with route mounting in `internal/api/server.go`.
- Review `internal/api/dashboard_exports.go` top-to-bottom, especially `resolveRunArtifacts`, `artifactByName`, and `exportDashboardBundle`.
- Validate with `go test ./...`.

### Technical details

Artifact names accepted by `/export/artifact/{name}`:

```text
input-db
output-db
session-jsonl
prompt
preset-json
hydration-db
```

## Step 18: Add export menu UI, validate exports, and suppress duplicate tool-result messages

This step completed the user-facing export phase and tightened the tool timeline after browser validation. The run header now has an `Export` menu with links for timeline JSON/YAML, session JSONL, RPC events, input/output SQLite databases, prompt/preset artifacts, hydration DB, frontend event JSON, and a full debug ZIP.

While validating against the real inventory reorder run, I also saw the remaining confusing `TOOLRESULT` message duplicates the user had complained about. The redesigned `ToolCard` made actual tool executions clearer, but old and future tool-result message entities could still render as separate assistant/message cards. I added frontend filtering for tool-result messages and backend mapper filtering for future RPC frames so tool output is represented by the coherent tool card rather than a duplicate prose-like message block.

### Prompt Context

**User prompt (verbatim):** (same as Step 14)

**Assistant interpretation:** Implement Phase 16: wire the export UI, validate it against the inventory reorder run, and fix any obvious timeline/debuggability defects found during validation.

**Inferred user intent:** The user wants the new debug/export features to be reachable in the actual dashboard and wants tool-result readability improved in practice, not only in isolated components.

**Commit (code):** `786e544` — "Add dashboard run export menu"

**Commit (code):** `d2879ff` — "Migrate legacy dashboard hydration schema"

**Commit (code):** `f20face` — "Hide duplicate tool result messages"

### What I did

- Added `web/src/services/exportUrls.ts` and tests.
- Added `RunExportMenu` with macOS1 styling.
- Wired the export menu into `RunHeader`.
- The menu exposes:
  - Timeline JSON;
  - Timeline YAML;
  - Session JSONL;
  - RPC Events JSON;
  - RPC Events JSONL;
  - Input DB;
  - Output DB;
  - Prompt Markdown;
  - Preset JSON;
  - Hydration DB;
  - Frontend Events JSON;
  - Full Debug ZIP.
- Added a legacy hydration DB migration in `dashboard.Service` for local/older `sessionstream` SQLite files missing ordinal columns.
- Hid duplicate `toolResult` message cards in the frontend timeline.
- Updated `frame_mapper.go` so future RPC `toolResult` message updates are ignored in favor of `tool_execution_*` entities.
- Validated backend export endpoints with the real inventory reorder run:
  - timeline JSON returned 62 entities;
  - RPC event export returned 2191 rows;
  - ZIP bundle downloaded and contained 13 files including `manifest.json`.
- Browser-smoked the dashboard and confirmed the selected run shows:
  - Export menu;
  - `TOOL CALL` cards;
  - entity ID toggle;
  - frontend stream recording controls.

### Why

- The user asked for download buttons and ZIP evidence so debugging no longer depends on screenshots.
- Duplicate `TOOLRESULT` cards were a major source of the weird formatting and confusion in the screenshots.

### What worked

- Full validation passed:
  - `go test ./...`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws ToolCard exportUrls`
  - `cd web && pnpm build`
- `devctl up --force --timeout 900s` completed after the stale process/schema issue was addressed.
- Export endpoints worked against `inventory-reorder-v1-20260514T194913.819471434`.

### What didn't work

- `devctl up` initially appeared successful while the dashboard backend had actually failed because an old stale `claw-agent serve` process still held port `8787`.
- Before killing that stale process, `curl` hit the old backend and returned the removed inline HTML UI instead of export JSON.
- After the stale process was killed, the current backend initially failed on the existing hydration DB with:
  - `Error: no such column: created_ordinal`
  - later, timeline export showed: `no such column: snapshot_ordinal`
- I manually migrated the local DB to validate the run, then added code-level migration in `dashboard.Service` so older dashboard hydration DBs are upgraded on startup.
- Vite still emits the known outDir and large chunk warnings.
- Browser still shows known dev warnings: initial WebSocket close warning and favicon 404.

### What I learned

- The old sessionstream hydration DB schema can survive across dashboard versions and break startup/export unless migrated.
- The inventory reorder run still contained historical duplicate `toolResult` message entities, so UI filtering is needed even if the backend mapper is fixed for future runs.

### What was tricky to build

- The export menu itself was straightforward; the tricky part was validating against a real run because local process state and old SQLite schema state made the first backend requests misleading.
- Tool-result duplication lives at two layers: old persisted frontend-visible message entities and future RPC frame mapping. The fix therefore needed both a frontend filter and a backend mapper guard.

### What warrants a second pair of eyes

- Review the legacy SQLite migration in `internal/dashboard/service.go`; it intentionally targets only known old sessionstream columns.
- Review the decision to hide all `toolResult` role messages. If print mode ever has tool results without tool execution entities, this may need a more nuanced fallback.
- Review export menu information architecture; it is complete but dense.

### What should be done in the future

- Add backend tests that create an old hydration DB schema and verify startup migration.
- Add Playwright assertions for export menu items and downloaded ZIP contents.
- Move frontend stream recording controls into the export menu/debug pane once the layout is finalized.

### Code review instructions

- Review `web/src/components/molecules/RunExportMenu/RunExportMenu.tsx` and `web/src/services/exportUrls.ts` first.
- Review `internal/dashboard/service.go` migration code separately.
- Review `internal/dashboard/frame_mapper.go` and `web/src/components/organisms/Timeline/Timeline.tsx` for duplicate tool-result filtering.
- Validate with the full command sequence and the inventory reorder run export curls.

### Technical details

Export endpoint validation used:

```bash
run_id='inventory-reorder-v1-20260514T194913.819471434'
curl -fsS "http://127.0.0.1:8787/api/dashboard/sessions/$run_id/export/timeline?format=json"
curl -fsS "http://127.0.0.1:8787/api/dashboard/sessions/$run_id/export/rpc-events?format=json"
curl -fsS -o /tmp/claw-debug-test.zip "http://127.0.0.1:8787/api/dashboard/sessions/$run_id/export/bundle.zip"
```

## Step 19: Remove Claw-local hydration DB migration and recreate the local DB

This step reverted the Claw-local schema migration for old dashboard hydration databases. The user clarified that the correct policy is to delete stale local hydration DBs and let `sessionstream` create a fresh database with its current schema, rather than keeping application-level compatibility code for an old development artifact.

I removed the migration helper from `internal/dashboard/service.go`, deleted the local `.claw-runs/devctl/dashboard-sessionstream.db` files, restarted the dev stack, and confirmed that `sessionstream` recreated the SQLite tables with the new ordinal-aware schema.

### Prompt Context

**User prompt (verbatim):** "just delete the old db and recreate it with the new sessionstream schema (which i guess sessionsteram does on its own)."

**Assistant interpretation:** Remove the migration code I added, delete the stale local dashboard hydration DB, and validate that sessionstream recreates the DB itself.

**Inferred user intent:** Avoid unnecessary backwards-compatibility/migration code for local scratch state; keep Claw simpler and let sessionstream own its schema.

**Commit (code):** `264420b` — "Remove dashboard hydration schema migration"

### What I did

- Removed `migrateLegacySessionstreamSQLite` and helper functions from `internal/dashboard/service.go`.
- Removed no-longer-needed imports:
  - `database/sql`
  - `os`
  - blank `modernc.org/sqlite` import.
- Restored `WithSQLitePath` to simply construct a sessionstream SQLite DSN and call `storesqlite.New`.
- Deleted local stale DB artifacts:
  - `.claw-runs/devctl/dashboard-sessionstream.db`
  - `.claw-runs/devctl/dashboard-sessionstream.db-shm`
  - `.claw-runs/devctl/dashboard-sessionstream.db-wal`
  - `.claw-runs/devctl/dashboard-sessionstream.db.pre-ordinal-migration`
- Restarted with `CLAW_DEVCTL_DOCKER_BUILD=0 devctl up --force --timeout 900s`.
- Confirmed the recreated DB has the new schema, including:
  - `sessionstream_sessions.snapshot_ordinal`
  - `sessionstream_entities.created_ordinal`
  - `sessionstream_entities.last_event_ordinal`.

### Why

- The old DB is scratch/dev hydration state, not user data.
- Keeping migration logic in Claw for a sessionstream-owned schema is unnecessary complexity.
- This matches the project preference to avoid backwards-compatibility shims unless explicitly required.

### What worked

- `go test ./internal/dashboard ./internal/api` passed after removing the migration.
- `devctl up --force --timeout 900s` passed after deleting the stale DB.
- `sessionstream` recreated `.claw-runs/devctl/dashboard-sessionstream.db` with the expected current schema.

### What didn't work

- N/A

### What I learned

- Fresh `sessionstream` SQLite initialization does create the correct schema automatically. The only issue was the stale local DB file.

### What was tricky to build

- The important part was not code but policy: this DB is disposable hydration/cache state, so deleting it is preferable to maintaining Claw-local migrations.

### What warrants a second pair of eyes

- Review whether the devctl profile should explicitly remove/recreate dashboard hydration DBs when the schema changes, or whether this should remain a manual developer action.

### What should be done in the future

- Document that deleting `.claw-runs/devctl/dashboard-sessionstream.db` is the intended recovery path for local schema drift.

### Code review instructions

- Review `internal/dashboard/service.go` to confirm the Claw-local migration code is gone.
- Validate by deleting the local dashboard DB and running `CLAW_DEVCTL_DOCKER_BUILD=0 devctl up --force --timeout 900s`.

### Technical details

Validation schema check:

```bash
sqlite3 .claw-runs/devctl/dashboard-sessionstream.db '.schema sessionstream_sessions' '.schema sessionstream_entities'
```

Expected current schema includes `snapshot_ordinal`, `created_ordinal`, and `last_event_ordinal`.
